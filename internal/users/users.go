// Package users is people: their accounts, roles, sign-ins and sessions.
package users

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/auth"
	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/limit"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Deps is what the module needs.
type Deps struct {
	DB      *postgres.DB
	Logger  *slog.Logger
	Tokens  *auth.Tokens
	BaseURL string // for the links in emails
}

// Users is the module.
type Users struct {
	Deps

	perPersonAndPlace, perPerson, perPlace, resets *limit.Limiter
}

// Tables are the module's: who hears of a change, and their names in the audit
// log. Anyone hears that their own account has changed.
var Tables = []domain.Table{
	{Name: "users", Label: "User", Heard: domain.HeardBy(domain.RoleAdmin).AndOwner("me")},
	{Name: "sessions", Heard: domain.HeardBy(domain.RoleAdmin)}, // only those of someone impersonating
}

// New makes the module.
func New(d Deps) *Users {
	const window = 15 * time.Minute
	return &Users{
		Deps:              d,
		perPersonAndPlace: limit.New(10, window),
		perPerson:         limit.New(50, window),
		// A whole office can share one address on the internet.
		perPlace: limit.New(300, window),
		resets:   limit.New(3, window),
	}
}

// User is a person with an account.
type User struct {
	ID           string        `json:"id"`
	Email        string        `json:"email"`
	Name         string        `json:"name"`
	Roles        []domain.Role `json:"roles"`
	Active       bool          `json:"active"`
	HasPassword  bool          `json:"hasPassword"`
	LastSignInAt *time.Time    `json:"lastSignInAt"`
	CreatedAt    time.Time     `json:"createdAt"`
	Can          Can           `json:"can"`
}

// Can is what the person looking may do to this user.
type Can struct {
	ChangeRoles  bool `json:"changeRoles"`
	Deactivate   bool `json:"deactivate"`
	Impersonate  bool `json:"impersonate"`
	SendPassword bool `json:"sendPassword"`
}

func (s *Users) present(ctx context.Context, actor domain.Actor, u store.User) User {
	out := User{
		ID:           u.ID,
		Email:        u.Email,
		Name:         u.Name,
		Roles:        roles(u.Roles),
		Active:       u.Active,
		HasPassword:  u.PasswordHash != nil,
		LastSignInAt: u.LastSignInAt,
		CreatedAt:    u.CreatedAt,
	}
	out.Can = Can{
		ChangeRoles:  may.Can(ctx, actor, ChangeRoles, u),
		Deactivate:   may.Can(ctx, actor, Deactivate, u),
		Impersonate:  may.Can(ctx, actor, Impersonate, u),
		SendPassword: may.Can(ctx, actor, SendPassword, u),
	}
	return out
}

func roles(names []string) []domain.Role {
	out := make([]domain.Role, 0, len(names))
	for _, n := range names {
		out = append(out, domain.Role(n))
	}
	return out
}

func normal(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// Search narrows a list of users. A zero field does not.
type Search struct {
	Text   string `query:"search"`
	Role   string `query:"role"`
	Active *bool  `query:"active"`
	domain.Paging
}

func (s *Users) get(ctx context.Context, actor domain.Actor, id string) (out User, err error) {
	err = s.DB.Read(ctx, func(q *store.Queries) error {
		u, err := q.GetUser(ctx, id)
		out = s.present(ctx, actor, u)
		return err
	})
	return out, err
}

func checkRoles(in []domain.Role) ([]string, error) {
	out := []string{}
	for _, r := range in {
		if !slices.Contains(domain.Roles, r) {
			return nil, domain.FieldErrors{"roles": "There is no role called " + string(r) + "."}
		}
		if !slices.Contains(out, string(r)) {
			out = append(out, string(r))
		}
	}
	slices.Sort(out)
	return out, nil
}

// anotherAdmin refuses to lose the last admin.
func anotherAdmin(ctx context.Context, q *store.Queries, but string) error {
	ids, err := q.LockAdmins(ctx)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(ids, func(id string) bool { return id != but }) {
		return domain.Rule("This is the only admin. Make someone else an admin first.")
	}
	return nil
}

// change does something to a user, if the actor may.
func (s *Users) change(
	ctx context.Context,
	actor domain.Actor,
	id string,
	action authz.Action,
	do func(*store.Queries, store.User) error,
) (User, error) {
	err := s.DB.InTx(ctx, actor, func(q *store.Queries) error {
		u, err := q.GetUser(ctx, id)
		if err != nil {
			return err
		}
		if err := may.Check(ctx, actor, action, u); err != nil {
			return err
		}
		return do(q, u)
	})
	if err != nil {
		return User{}, err
	}
	return s.get(ctx, actor, id)
}

// Account is one to make.
type Account struct {
	Email string        `json:"email"`
	Name  string        `json:"name"`
	Roles []domain.Role `json:"roles"`
	// Password is for the command line only; an empty one means an invitation.
	Password string `json:"-"`
}
