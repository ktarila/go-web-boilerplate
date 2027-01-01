package users

// The module's actions: what the web server, the command line and the
// app ask of it.

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ktarila/go-web-boilerplate/internal/audit"
	"github.com/ktarila/go-web-boilerplate/internal/auth"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/validate"
)

// Add makes an account and returns its id. Without a password the person is
// emailed a link to set their own. Admins only; and only the command line may
// give a password, for the first admin and for sample data.
func (s *Users) Add(ctx context.Context, actor domain.Actor, in Account) (string, error) {
	if !actor.Is(domain.RoleAdmin) || (in.Password != "" && actor.Source != domain.SourceCLI) {
		return "", domain.ErrForbidden
	}
	in.Email = normal(in.Email)
	v := validate.New()
	v.Text("name", &in.Name, validate.Required, validate.Max(120))
	v.Text("email", &in.Email, validate.Required, validate.Email)
	if in.Password != "" {
		if wrong := auth.CheckPassword(in.Password); wrong != "" { // not Text, which would trim it
			v.Add("password", wrong)
		}
	}
	if err := v.Err(); err != nil {
		return "", err
	}
	names, err := checkRoles(in.Roles)
	if err != nil {
		return "", err
	}
	var hash *string
	if in.Password != "" {
		h, err := auth.HashPassword(in.Password)
		if err != nil {
			return "", err
		}
		hash = &h
	}
	id := domain.NewID()
	err = s.DB.InTx(ctx, actor, func(q *store.Queries) error {
		if err := q.InsertUser(ctx, store.InsertUserParams{
			ID:           id,
			Email:        in.Email,
			Name:         in.Name,
			Roles:        names,
			PasswordHash: hash,
		}); err != nil {
			return err
		}
		if hash == nil {
			return s.sendWelcome(ctx, q, id, in.Email, in.Name)
		}
		return nil
	})
	if errors.Is(err, domain.ErrConflict) {
		return "", domain.FieldErrors{"email": "Someone already has an account with this address."}
	}
	return id, err
}

// ActorFor is who a user is now, for work done later in their name, such as a
// spreadsheet they asked for. Refused if their account is no longer active.
func (s *Users) ActorFor(ctx context.Context, id string) (domain.Actor, error) {
	var u store.User
	err := s.DB.Read(ctx, func(q *store.Queries) (err error) {
		u, err = q.GetUser(ctx, id)
		return err
	})
	if err != nil {
		return domain.Actor{}, err
	}
	if !u.Active {
		return domain.Actor{}, domain.ErrForbidden
	}
	return domain.Web(u.ID, roles(u.Roles)), nil
}

// ForgotPassword emails a link, if there is such an account. It says nothing
// either way, so nobody can use it to learn who has one.
func (s *Users) ForgotPassword(ctx context.Context, place, email string) error {
	email = normal(email)
	if !s.perPlace.Take(place) || !s.resets.Take(email) {
		return domain.ErrTooMany
	}
	err := s.DB.InTx(ctx, domain.Visitor, func(q *store.Queries) error {
		u, err := q.GetUserByEmail(ctx, email)
		if err != nil || !u.Active {
			return err
		}
		return s.sendReset(ctx, q, u, false)
	})
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	return err
}

// SendPasswordLink emails someone a link to set their password. Admins only.
func (s *Users) SendPasswordLink(ctx context.Context, actor domain.Actor, id string) error {
	_, err := s.change(ctx, actor, id, SendPassword, func(q *store.Queries, u store.User) error {
		if err := audit.Note(ctx, q, "sent a password link", "users", u.ID, nil); err != nil {
			return err
		}
		return s.sendReset(ctx, q, u, true)
	})
	return err
}

// SetPassword sets a password using an emailed link, and signs the person out
// everywhere.
func (s *Users) SetPassword(ctx context.Context, secret, password string) error {
	if m := auth.CheckPassword(password); m != "" {
		return domain.FieldErrors{"password": m}
	}
	spent := domain.Rule(
		"This link has expired or has been used. Ask for a new one with Forgot password.",
	)
	hash := auth.HashSecret(secret)
	var userID string
	err := s.DB.Read(ctx, func(q *store.Queries) (err error) {
		userID, err = q.GetPasswordLink(ctx, hash)
		return err
	})
	if errors.Is(err, domain.ErrNotFound) {
		return spent
	}
	if err != nil {
		return err
	}
	// They hold the link, so it is them.
	return s.DB.InTx(ctx, domain.Web(userID, nil), func(q *store.Queries) error {
		if n, err := q.DeletePasswordLink(ctx, hash); err != nil {
			return err
		} else if n == 0 {
			return spent
		}
		return savePassword(ctx, q, userID, password, "")
	})
}

// ChangePassword changes the actor's own password, and signs them out
// everywhere else.
func (s *Users) ChangePassword(
	ctx context.Context,
	actor domain.Actor,
	current, next string,
) error {
	if actor.UserID == "" {
		return domain.ErrForbidden
	}
	if !s.perPersonAndPlace.Take(actor.UserID) {
		return domain.ErrTooMany
	}
	if m := auth.CheckPassword(next); m != "" {
		return domain.FieldErrors{"password": m}
	}
	var hash *string
	err := s.DB.Read(ctx, func(q *store.Queries) error {
		u, err := q.GetUser(ctx, actor.UserID)
		hash = u.PasswordHash
		return err
	})
	if err != nil {
		return err
	}
	if hash == nil {
		return domain.Rule("You have no password yet. Sign out and use Forgot password to set one.")
	}
	if !auth.VerifyPassword(hash, current) {
		return domain.FieldErrors{"current": "That is not your password."}
	}
	return s.DB.InTx(ctx, actor, func(q *store.Queries) error {
		return savePassword(ctx, q, actor.UserID, next, actor.SessionID)
	})
}

// PasswordLinkFor makes a link for an administrator at the command line to
// pass on by hand, for when email is not working.
func (s *Users) PasswordLinkFor(
	ctx context.Context,
	actor domain.Actor,
	id string,
) (url string, err error) {
	if actor.Source != domain.SourceCLI {
		return "", domain.ErrForbidden
	}
	_, err = s.change(ctx, actor, id, SendPassword, func(q *store.Queries, u store.User) error {
		if err := audit.Note(ctx, q, "made a password link", "users", u.ID, nil); err != nil {
			return err
		}
		url, err = s.link(ctx, q, u.ID, resetFor)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("make a link: %w", err)
	}
	return url, nil
}

// SignIn signs someone in with a password. place is their address on the internet.
func (s *Users) SignIn(ctx context.Context, place, email, password string) (Grant, error) {
	email = normal(email)
	if !s.perPlace.Take(place) || !s.perPerson.Take(email) || !s.perPersonAndPlace.Take(email+" "+place) {
		return Grant{}, domain.ErrTooMany
	}
	var u store.User
	err := s.DB.Read(ctx, func(q *store.Queries) (err error) {
		u, err = q.GetUserByEmail(ctx, email)
		return err
	})
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return Grant{}, err
	}
	// The same answer, after the same time, whatever was wrong.
	if !auth.VerifyPassword(u.PasswordHash, password) || !u.Active {
		return Grant{}, errWrong
	}
	s.perPersonAndPlace.Forget(email + " " + place)
	s.perPerson.Forget(email)
	return s.open(ctx, u)
}

// Refresh exchanges a cookie for a new token and a new cookie. A cookie used
// twice has been copied, so its session ends.
func (s *Users) Refresh(ctx context.Context, cookie string) (g Grant, err error) {
	refused := false
	err = s.DB.InTx(ctx, domain.Visitor, func(q *store.Queries) error {
		hash := auth.HashSecret(cookie)
		t, err := q.LockRefreshToken(ctx, store.LockRefreshTokenParams{
			Hash:         hash,
			GraceSeconds: grace,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			refused = true
			return nil
		}
		if err != nil {
			return err
		}
		if t.Replayed {
			refused = true
			s.Logger.WarnContext(
				ctx,
				"a used sign-in cookie was sent again; its session is ended",
				"session", t.SessionID,
			)
			return q.EndSession(ctx, t.SessionID) // committed, though the caller is refused
		}
		if t.Expired {
			refused = true
			return nil
		}
		if _, err := q.GetLiveSession(ctx, t.SessionID); errors.Is(err, pgx.ErrNoRows) {
			refused = true
			return nil
		} else if err != nil {
			return err
		}
		if err := q.UseRefreshToken(ctx, hash); err != nil {
			return err
		}
		g, err = s.grant(ctx, q, t.SessionID)
		return err
	})
	if err == nil && refused {
		err = domain.ErrUnauthenticated
	}
	return g, err
}

// SignOut ends the cookie's session. While impersonating, the admin's own too.
func (s *Users) SignOut(ctx context.Context, cookie string) error {
	err := s.DB.InTx(ctx, domain.Visitor, func(q *store.Queries) error {
		t, err := q.LockRefreshToken(ctx, store.LockRefreshTokenParams{
			Hash: auth.HashSecret(cookie),
		})
		if err != nil {
			return err
		}
		if live, err := q.GetLiveSession(ctx, t.SessionID); err == nil && live.ParentID != nil {
			if err := q.EndSession(ctx, *live.ParentID); err != nil {
				return err
			}
		}
		return q.EndSession(ctx, t.SessionID)
	})
	if errors.Is(err, domain.ErrNotFound) {
		return nil // already out
	}
	return err
}

// Authenticate is who a token belongs to, as they stand now, and when the
// token expires.
func (s *Users) Authenticate(
	ctx context.Context,
	token string,
) (actor domain.Actor, expires time.Time, err error) {
	id, expires, err := s.Tokens.Verify(token)
	if err != nil {
		return actor, expires, domain.ErrUnauthenticated
	}
	err = s.DB.Read(ctx, func(q *store.Queries) error {
		live, err := q.GetLiveSession(ctx, id)
		if err != nil {
			return err
		}
		actor = domain.Web(live.UserID, roles(live.Roles))
		actor.SessionID = id
		if live.ImpersonatorID != nil {
			actor.ImpersonatorID = *live.ImpersonatorID
		}
		return nil
	})
	if errors.Is(err, domain.ErrNotFound) {
		err = domain.ErrUnauthenticated
	}
	return actor, expires, err
}

// Me is the actor.
func (s *Users) Me(ctx context.Context, actor domain.Actor) (me Me, err error) {
	err = s.DB.Read(ctx, func(q *store.Queries) error {
		u, err := q.GetUser(ctx, actor.UserID)
		if err != nil {
			return err
		}
		me = Me{
			ID:          u.ID,
			Name:        u.Name,
			Email:       u.Email,
			Roles:       actor.Roles,
			HasPassword: u.PasswordHash != nil,
		}
		if actor.ImpersonatorID != "" {
			admin, err := q.GetUser(ctx, actor.ImpersonatorID)
			if err != nil {
				return err
			}
			me.Impersonator = &admin.Name
		}
		return nil
	})
	return me, err
}

// Impersonate signs an admin in as someone else.
func (s *Users) Impersonate(
	ctx context.Context,
	actor domain.Actor,
	id string,
) (g Grant, err error) {
	_, err = s.change(ctx, actor, id, Impersonate, func(q *store.Queries, u store.User) error {
		session := domain.NewID()
		err := q.InsertSession(ctx, store.InsertSessionParams{
			ID:             session,
			UserID:         u.ID,
			ImpersonatorID: &actor.UserID,
			ParentID:       &actor.SessionID,
		})
		if err != nil {
			return err
		}
		if err := audit.Note(ctx, q, "started impersonating", "users", u.ID, nil); err != nil {
			return err
		}
		g, err = s.grant(ctx, q, session)
		return err
	})
	return g, err
}

// StopImpersonating returns an admin to their own session.
func (s *Users) StopImpersonating(ctx context.Context, actor domain.Actor) (g Grant, err error) {
	err = s.DB.InTx(ctx, actor, func(q *store.Queries) error {
		live, err := q.GetLiveSession(ctx, actor.SessionID)
		if err != nil {
			return err
		}
		if live.ParentID == nil {
			return domain.Rule("You are not impersonating anyone.")
		}
		if err := q.EndSession(ctx, live.ID); err != nil {
			return err
		}
		if err := audit.Note(ctx, q, "stopped impersonating", "users", live.UserID, nil); err != nil {
			return err
		}
		g, err = s.grant(ctx, q, *live.ParentID)
		return err
	})
	return g, err
}

// Impersonations is a page of them, newest first. Admins only.
func (s *Users) Impersonations(
	ctx context.Context,
	actor domain.Actor,
	in domain.Paging,
) (domain.Page[Impersonation], error) {
	if !actor.Is(domain.RoleAdmin) {
		return domain.Page[Impersonation]{}, domain.ErrForbidden
	}
	var out []Impersonation
	var total int64
	err := s.DB.Read(ctx, func(q *store.Queries) error {
		rows, err := q.ListImpersonations(ctx, store.ListImpersonationsParams{
			Sort: in.Sort,
			Lim:  in.Limit(),
			Off:  in.Offset(),
		})
		for _, r := range rows {
			total = r.Total
			out = append(out, Impersonation{
				r.ID,
				r.Impersonator,
				r.Person,
				r.PersonID,
				r.CreatedAt,
				r.EndedAt,
			})
		}
		return err
	})
	return domain.NewPage(out, total, in), err
}

// List is a page of users, by name. Admins only.
func (s *Users) List(
	ctx context.Context,
	actor domain.Actor,
	in Search,
) (domain.Page[User], error) {
	if !actor.Is(domain.RoleAdmin) {
		return domain.Page[User]{}, domain.ErrForbidden
	}
	var out []User
	var total int64
	err := s.DB.Read(ctx, func(q *store.Queries) error {
		rows, err := q.ListUsers(ctx, store.ListUsersParams{
			Search: strings.TrimSpace(in.Text),
			Role:   in.Role,
			Active: in.Active,
			Sort:   in.Sort,
			Lim:    in.Limit(),
			Off:    in.Offset(),
		})
		for _, r := range rows {
			total = r.Total
			out = append(out, s.present(ctx, actor, r.User))
		}
		return err
	})
	return domain.NewPage(out, total, in.Paging), err
}

// Get is one user. Admins only.
func (s *Users) Get(ctx context.Context, actor domain.Actor, id string) (User, error) {
	if !actor.Is(domain.RoleAdmin) {
		return User{}, domain.ErrForbidden
	}
	return s.get(ctx, actor, id)
}

// FindByEmail is one user. Admins only.
func (s *Users) FindByEmail(ctx context.Context, actor domain.Actor, email string) (User, error) {
	if !actor.Is(domain.RoleAdmin) {
		return User{}, domain.ErrForbidden
	}
	var id string
	err := s.DB.Read(ctx, func(q *store.Queries) error {
		u, err := q.GetUserByEmail(ctx, normal(email))
		id = u.ID
		return err
	})
	if errors.Is(err, domain.ErrNotFound) {
		return User{}, domain.Rule("Nobody here has the email address " + normal(email) + ".")
	}
	if err != nil {
		return User{}, err
	}
	return s.get(ctx, actor, id)
}

// SetRoles replaces someone's roles. Admins only.
func (s *Users) SetRoles(
	ctx context.Context,
	actor domain.Actor,
	id string,
	to []domain.Role,
) (User, error) {
	names, err := checkRoles(to)
	if err != nil {
		return User{}, err
	}
	return s.change(ctx, actor, id, ChangeRoles, func(q *store.Queries, u store.User) error {
		if !slices.Contains(names, string(domain.RoleAdmin)) && slices.Contains(u.Roles, string(domain.RoleAdmin)) {
			if u.ID == actor.UserID || u.ID == actor.ImpersonatorID {
				return domain.Rule("You cannot remove your own admin role. Ask another admin.")
			}
			if err := anotherAdmin(ctx, q, u.ID); err != nil {
				return err
			}
		}
		return q.SetUserRoles(ctx, store.SetUserRolesParams{ID: u.ID, Roles: names})
	})
}

// SetActive lets someone sign in, or stops them at once. Admins only.
func (s *Users) SetActive(
	ctx context.Context,
	actor domain.Actor,
	id string,
	active bool,
) (User, error) {
	action := Deactivate
	if active {
		action = Activate
	}
	return s.change(ctx, actor, id, action, func(q *store.Queries, u store.User) error {
		if active {
			return q.SetUserActive(ctx, store.SetUserActiveParams{ID: u.ID, Active: true})
		}
		if slices.Contains(u.Roles, string(domain.RoleAdmin)) {
			if err := anotherAdmin(ctx, q, u.ID); err != nil {
				return err
			}
		}
		if err := q.EndUserSessions(ctx, store.EndUserSessionsParams{UserID: u.ID}); err != nil {
			return err
		}
		if err := q.DeleteUserPasswordLinks(ctx, u.ID); err != nil {
			return err
		}
		return q.SetUserActive(ctx, store.SetUserActiveParams{ID: u.ID, Active: false})
	})
}

// Housekeep clears away sessions and links long past use.
func (s *Users) Housekeep(ctx context.Context, actor domain.Actor) (removed int64, err error) {
	err = s.DB.InTx(ctx, actor, func(q *store.Queries) error {
		if err := q.EndAbandonedImpersonations(ctx); err != nil {
			return err
		}
		removed, err = q.DeleteOldSignIns(ctx)
		return err
	})
	return removed, err
}
