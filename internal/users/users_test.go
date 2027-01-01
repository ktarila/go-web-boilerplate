package users_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/auth"
	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/users"
)

func refused(t *testing.T, what string, err error) {
	t.Helper()
	var rule *domain.RuleError
	var fields domain.FieldErrors
	if !errors.As(err, &rule) &&
		!errors.As(err, &fields) &&
		!errors.Is(err, domain.ErrForbidden) &&
		!errors.Is(err, domain.ErrUnauthenticated) {
		t.Errorf("%s: want a refusal, got %v", what, err)
	}
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestSignInGivesTheSameAnswerWhateverIsWrong(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	a.User("aisha@example.com")
	gone := a.User("gone@example.com")
	_, err := a.Users.SetActive(ctx, apptest.Admin, gone, false)
	ok(t, err)

	said := map[string]bool{}
	for _, c := range [][2]string{
		{"aisha@example.com", "wrong"},
		{"nobody@example.com", apptest.Password},
		{"gone@example.com", apptest.Password},
		{"", ""},
	} {
		_, err := a.Users.SignIn(ctx, "192.0.2.1", c[0], c[1])
		refused(t, c[0], err)
		said[err.Error()] = true
	}
	if len(said) != 1 {
		t.Errorf("the answers differ: %v", said)
	}
	if _, err := a.Users.SignIn(ctx, "192.0.2.1", " Aisha@Example.com ", apptest.Password); err != nil {
		t.Errorf("capitals and spaces in the address: %v", err)
	}
}

func TestGuessingAPasswordIsSlowed(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	a.User("aisha@example.com")
	for range 10 {
		_, err := a.Users.SignIn(ctx, "192.0.2.1", "aisha@example.com", "guess")
		refused(t, "a guess", err)
	}
	if _, err := a.Users.SignIn(
		ctx,
		"192.0.2.1",
		"aisha@example.com",
		apptest.Password,
	); !errors.Is(err, domain.ErrTooMany) {
		t.Errorf("after ten guesses: %v", err)
	}
	if _, err := a.Users.SignIn(ctx, "192.0.2.2", "aisha@example.com", apptest.Password); err != nil {
		t.Errorf("the real person, elsewhere: %v", err)
	}
}

func TestARefreshCookieWorksOnceAndACopyEndsTheSession(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	a.User("aisha@example.com")
	first, _ := a.SignIn("aisha@example.com")
	second, err := a.Users.Refresh(ctx, first.Cookie)
	ok(t, err)

	// Two quick reloads can send the same cookie; that is not theft.
	_, err = a.Users.Refresh(ctx, first.Cookie)
	ok(t, err)

	a.SQL(`UPDATE refresh_tokens SET used_at = used_at - interval '1 minute'`)
	_, err = a.Users.Refresh(ctx, first.Cookie)
	refused(t, "a used cookie", err)
	_, err = a.Users.Refresh(ctx, second.Cookie)
	refused(t, "the real cookie, once a copy has been seen", err)
	_, _, err = a.Users.Authenticate(ctx, second.Token)
	refused(t, "the session's token", err)
}

func TestTheCookieOutlastsTheTokenButNotHalfAnHourIdle(t *testing.T) {
	a := apptest.New(t)
	a.User("aisha@example.com")
	first, _ := a.SignIn("aisha@example.com")
	second, err := a.Users.Refresh(t.Context(), first.Cookie)
	ok(t, err)
	for _, g := range []users.Grant{first, second} {
		if g.CookieFor != 30*time.Minute || auth.AccessTTL >= g.CookieFor {
			t.Errorf("the cookie lasts %v and the token %v", g.CookieFor, auth.AccessTTL)
		}
	}
}

func TestExpiredAndInventedCookiesAreRefused(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	a.User("aisha@example.com")
	g, _ := a.SignIn("aisha@example.com")
	_, err := a.Users.Refresh(ctx, "invented")
	refused(t, "an invented cookie", err)
	a.SQL(`UPDATE refresh_tokens SET expires_at = now()`)
	_, err = a.Users.Refresh(ctx, g.Cookie)
	refused(t, "an expired cookie", err)
}

func TestSignOutAndDeactivationTakeEffectAtOnce(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	id := a.User("aisha@example.com")

	g, _ := a.SignIn("aisha@example.com")
	ok(t, a.Users.SignOut(ctx, g.Cookie))
	_, _, err := a.Users.Authenticate(ctx, g.Token)
	refused(t, "a token after signing out", err)

	g, _ = a.SignIn("aisha@example.com")
	_, err = a.Users.SetActive(ctx, apptest.Admin, id, false)
	ok(t, err)
	_, _, err = a.Users.Authenticate(ctx, g.Token)
	refused(t, "a deactivated person's token", err)
	_, err = a.Users.Refresh(ctx, g.Cookie)
	refused(t, "a deactivated person's cookie", err)

	// Coming back does not bring the old session back with them.
	_, err = a.Users.SetActive(ctx, apptest.Admin, id, true)
	ok(t, err)
	_, _, err = a.Users.Authenticate(ctx, g.Token)
	refused(t, "the old token, after being reactivated", err)
}

func TestARoleChangeTakesEffectAtOnce(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	id := a.User("aisha@example.com")
	g, before := a.SignIn("aisha@example.com")
	if before.Is(domain.RoleUser) {
		t.Fatal("already a user")
	}
	_, err := a.Users.SetRoles(ctx, apptest.Admin, id, []domain.Role{domain.RoleAdmin})
	ok(t, err)
	if after := a.Actor(g); !after.Is(domain.RoleUser) {
		t.Errorf("an admin is not also a user: %v", after.Roles)
	}
}

func TestAPasswordLinkWorksOnceAndSignsOutEverywhere(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	a.User("aisha@example.com")
	old, _ := a.SignIn("aisha@example.com")

	ok(t, a.Users.ForgotPassword(ctx, "192.0.2.1", "nobody@example.com"))
	if n := apptest.One[int](a, `SELECT count(*) FROM emails`); n != 0 {
		t.Errorf("%d emails for an account that does not exist", n)
	}
	ok(t, a.Users.ForgotPassword(ctx, "192.0.2.1", "Aisha@example.com"))
	link := a.PasswordLink("aisha@example.com")
	// The copy an administrator can read must not let them use the link.
	if n := apptest.One[int](
		a,
		`SELECT count(*) FROM emails WHERE view_body = '' OR view_body LIKE '%/set-password#%'`,
	); n != 0 {
		t.Errorf("%d kept copies are empty or hold a password link", n)
	}

	refused(t, "a short password", a.Users.SetPassword(ctx, link, "short"))
	ok(t, a.Users.SetPassword(ctx, link, "a brand new password"))
	refused(t, "the link again", a.Users.SetPassword(ctx, link, "another new password"))
	refused(t, "an invented link", a.Users.SetPassword(ctx, "invented", "another new password"))

	_, _, err := a.Users.Authenticate(ctx, old.Token)
	refused(t, "the old session", err)
	_, err = a.Users.SignIn(ctx, "192.0.2.1", "aisha@example.com", apptest.Password)
	refused(t, "the old password", err)
	_, err = a.Users.SignIn(ctx, "192.0.2.1", "aisha@example.com", "a brand new password")
	ok(t, err)
	if n := apptest.One[int](a, `SELECT count(*) FROM audit_log WHERE changes::text LIKE '%$2a$%'`); n != 0 {
		t.Error("a password hash is in the audit log")
	}
}

func TestAnExpiredPasswordLinkIsRefused(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	id := a.User("aisha@example.com")
	ok(t, a.Users.SendPasswordLink(ctx, apptest.Admin, id))
	a.SQL(`UPDATE password_links SET expires_at = now()`)
	refused(
		t,
		"an expired link",
		a.Users.SetPassword(ctx, a.PasswordLink("aisha@example.com"), "a brand new password"),
	)
}

func TestChangingYourPasswordKeepsThisSessionOnly(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	a.User("aisha@example.com")
	here, actor := a.SignIn("aisha@example.com")
	elsewhere, _ := a.SignIn("aisha@example.com")
	refused(
		t,
		"the wrong current password",
		a.Users.ChangePassword(ctx, actor, "wrong", "a brand new password"),
	)
	ok(t, a.Users.ChangePassword(ctx, actor, apptest.Password, "a brand new password"))
	a.Actor(here)
	_, _, err := a.Users.Authenticate(ctx, elsewhere.Token)
	refused(t, "the other session", err)
}

func TestWhileImpersonatingTheAuditLogNamesBoth(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	boss, aisha := a.User("boss@example.com", domain.RoleAdmin),
		a.User("aisha@example.com", domain.RoleAdmin)
	musa := a.User("musa@example.com")
	own, admin := a.SignIn("boss@example.com")

	g, err := a.Users.Impersonate(ctx, admin, aisha)
	ok(t, err)
	acting := a.Actor(g)
	if acting.UserID != aisha || acting.ImpersonatorID != boss {
		t.Fatalf("acting as %+v", acting)
	}
	_, err = a.Users.Impersonate(ctx, acting, musa)
	refused(t, "impersonating while impersonating", err)
	_, err = a.Users.SetActive(ctx, acting, musa, false)
	ok(t, err)
	both := apptest.One[bool](
		a,
		`SELECT actor_id = $1 AND impersonator_id = $2 FROM audit_log WHERE subject_id = $3 AND action = 'changed'`,
		aisha,
		boss,
		musa,
	)
	if !both {
		t.Error("the audit log does not name both people")
	}
	_, err = a.Users.SetActive(ctx, acting, boss, false)
	refused(t, "deactivating yourself through someone else", err)
	_, err = a.Users.SetRoles(ctx, acting, boss, nil)
	refused(t, "removing your own admin role through someone else", err)

	back, err := a.Users.StopImpersonating(ctx, acting)
	ok(t, err)
	if who := a.Actor(back); who.UserID != boss || who.ImpersonatorID != "" {
		t.Errorf("back as %+v", who)
	}
	_, _, err = a.Users.Authenticate(ctx, g.Token)
	refused(t, "the impersonation, once stopped", err)
	a.Actor(own)

	list, err := a.Users.Impersonations(ctx, admin, domain.Paging{})
	ok(t, err)
	if len(list.Items) != 1 || list.Items[0].EndedAt == nil {
		t.Errorf("listed as %+v", list.Items)
	}
}

func TestImpersonatingEndsWithTheAdminsOwnSession(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	boss := a.User("boss@example.com", domain.RoleAdmin)
	a.User("other@example.com", domain.RoleAdmin)
	musa := a.User("musa@example.com")

	_, admin := a.SignIn("boss@example.com")
	g, err := a.Users.Impersonate(ctx, admin, musa)
	ok(t, err)
	_, err = a.Users.SetRoles(ctx, apptest.Admin, boss, nil)
	ok(t, err)
	_, _, err = a.Users.Authenticate(ctx, g.Token)
	refused(t, "an impersonator who is no longer an admin", err)

	_, err = a.Users.SetRoles(ctx, apptest.Admin, boss, []domain.Role{domain.RoleAdmin})
	ok(t, err)
	own, admin := a.SignIn("boss@example.com")
	g, err = a.Users.Impersonate(ctx, admin, musa)
	ok(t, err)
	ok(t, a.Users.SignOut(ctx, g.Cookie))
	_, _, err = a.Users.Authenticate(ctx, own.Token)
	refused(t, "the admin's own session, after signing out", err)
}

func TestOnlyAdminsManageUsers(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	id := a.User("aisha@example.com")
	var others []domain.Role
	for _, r := range domain.Roles {
		if r != domain.RoleAdmin {
			others = append(others, r)
		}
	}
	nosy := domain.Web(a.User("nosy@example.com"), others)
	_, e1 := a.Users.List(ctx, nosy, users.Search{})
	_, e2 := a.Users.Get(ctx, nosy, id)
	_, e3 := a.Users.SetRoles(ctx, nosy, id, nil)
	_, e4 := a.Users.SetActive(ctx, nosy, id, false)
	_, e7 := a.Users.Impersonate(ctx, nosy, id)
	_, e8 := a.Users.Impersonations(ctx, nosy, domain.Paging{})
	_, e9 := a.Users.Add(ctx, nosy, users.Account{Email: "x@example.com", Name: "X"})
	for i, err := range []error{
		e1,
		e2,
		e3,
		e4,
		e7,
		e8,
		e9,
		a.Users.SendPasswordLink(ctx, nosy, id),
	} {
		if !errors.Is(err, domain.ErrForbidden) {
			t.Errorf("%d: %v", i, err)
		}
	}
}

func TestAListIsSortedAndPaged(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	for i := range 12 {
		a.User(fmt.Sprintf("u%02d@example.com", i))
	}
	for _, sort := range []string{
		"", "name", "-name", "department", "-department", "state", "-state", "signedIn",
		"-signedIn", "password_hash",
	} {
		seen := map[string]bool{}
		for n := 1; n <= 2; n++ {
			page, err := a.Users.List(ctx, apptest.Admin, users.Search{
				Paging: domain.Paging{Page: n, Size: 10, Sort: sort},
			})
			ok(t, err)
			if page.Size != 10 || page.Total != 12 {
				t.Fatalf("%q: %d rows a page, %d in all", sort, page.Size, page.Total)
			}
			for _, u := range page.Items {
				seen[u.Email] = true
			}
		}
		if len(seen) != 12 {
			t.Errorf("%q: the pages show %d of 12", sort, len(seen))
		}
	}
	first := func(sort string) string {
		page, err := a.Users.List(ctx, apptest.Admin, users.Search{
			Paging: domain.Paging{Sort: sort, Size: 1_000_000},
		})
		ok(t, err)
		if page.Size != domain.PageSize {
			t.Errorf("a page of %d", page.Size)
		}
		return page.Items[0].Name
	}
	if up, down := first("name"), first("-name"); up >= down {
		t.Errorf("by name: %s; the other way: %s", up, down)
	}
}

func TestTheLastAdminStays(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	boss := a.User("boss@example.com", domain.RoleAdmin)
	_, admin := a.SignIn("boss@example.com")
	for _, actor := range []domain.Actor{admin, apptest.Admin} {
		_, err := a.Users.SetRoles(ctx, actor, boss, nil)
		refused(t, "removing the only admin's role", err)
		_, err = a.Users.SetActive(ctx, actor, boss, false)
		refused(t, "deactivating the only admin", err)
	}
	a.User("other@example.com", domain.RoleAdmin)
	_, err := a.Users.SetRoles(ctx, admin, boss, nil)
	refused(t, "removing your own admin role", err)
	_, err = a.Users.SetRoles(ctx, apptest.Admin, boss, nil)
	ok(t, err)
}

func TestTheAuditLogIsPermanent(t *testing.T) {
	a := apptest.New(t)
	a.User("aisha@example.com")
	for _, sql := range []string{
		`DELETE FROM audit_log`,
		`UPDATE audit_log SET action = 'x'`,
		`TRUNCATE audit_log`,
	} {
		if err := a.Try(sql); err == nil {
			t.Errorf("%s worked", sql)
		}
	}
	if label := apptest.One[string](
		a,
		`SELECT source || ' ' || label FROM audit_log WHERE subject = 'users' LIMIT 1`,
	); label != "cli test" {
		t.Errorf("a command is recorded as %q", label)
	}
}

func TestHousekeepingKeepsLiveSessions(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	a.User("aisha@example.com")
	live, _ := a.SignIn("aisha@example.com")
	dead, _ := a.SignIn("aisha@example.com")
	a.SQL(`UPDATE sessions SET created_at = now() - interval '30 days'`)
	a.SQL(
		`UPDATE refresh_tokens SET expires_at = now() - interval '2 days' WHERE session_id <> (SELECT min(session_id::text)::uuid FROM refresh_tokens)`,
	)
	n, err := a.Users.Housekeep(ctx, apptest.Admin)
	ok(t, err)
	if n == 0 {
		t.Error("nothing removed")
	}
	if _, err := a.Users.Refresh(ctx, live.Cookie); err != nil {
		t.Errorf("a live session was removed: %v", err)
	}
	_, err = a.Users.Refresh(ctx, dead.Cookie)
	refused(t, "the old session", err)
	// The token row goes first and its session on the next run.
	_, err = a.Users.Housekeep(ctx, apptest.Admin)
	ok(t, err)
	if n := apptest.One[int](a, `SELECT count(*) FROM sessions`); n != 1 {
		t.Errorf("%d sessions left", n)
	}
}

func TestVote(t *testing.T) {
	admin := domain.Web("admin", []domain.Role{domain.RoleAdmin})
	acting := admin
	acting.ImpersonatorID = "other-admin"
	on, off := store.User{ID: "u", Active: true}, store.User{ID: "u"}
	me, behind := store.User{ID: "admin", Active: true}, store.User{ID: "other-admin", Active: true}
	for _, c := range []struct {
		what   string
		actor  domain.Actor
		action authz.Action
		of     store.User
		want   bool
	}{
		{"an admin impersonates", admin, users.Impersonate, on, true},
		{"an admin impersonates a deactivated person", admin, users.Impersonate, off, false},
		{"an admin impersonates themself", admin, users.Impersonate, me, false},
		{"someone impersonating impersonates", acting, users.Impersonate, on, false},
		{"the command line impersonates", domain.Command("x"), users.Impersonate, on, false},
		{"an admin deactivates", admin, users.Deactivate, on, true},
		{"an admin deactivates themself", admin, users.Deactivate, me, false},
		{"an admin deactivates themself through another", acting, users.Deactivate, behind, false},
		{
			"a non-admin deactivates",
			domain.Web("x", []domain.Role{domain.RoleUser}),
			users.Deactivate,
			on,
			false,
		},
		{"an unknown action", admin, "user.explode", on, false},
	} {
		if got := authz.NewVoter(users.Vote).Can(t.Context(), c.actor, c.action, c.of); got != c.want {
			t.Errorf("%s: %v", c.what, got)
		}
	}
}

func TestAnAdminInvitesSomeone(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	a.User("boss@example.com", domain.RoleAdmin)
	_, admin := a.SignIn("boss@example.com")

	id, err := a.Users.Add(ctx, admin, users.Account{
		Email: " New@Example.com ",
		Name:  "New Person",
		Roles: []domain.Role{domain.RoleAdmin},
	})
	ok(t, err)
	u, err := a.Users.Get(ctx, admin, id)
	ok(t, err)
	if u.Email != "new@example.com" || u.HasPassword || !slices.Equal(u.Roles, []domain.Role{domain.RoleAdmin}) {
		t.Errorf("added %+v", u)
	}
	ok(t, a.Users.SetPassword(ctx, a.PasswordLink(u.Email), apptest.Password))
	if _, actor := a.SignIn(u.Email); !actor.Is(domain.RoleUser) {
		t.Errorf("signed in with %v", actor.Roles)
	}

	for field, in := range map[string]users.Account{
		"email": {Email: "new@example.com", Name: "Again"},
		"name":  {Email: "other@example.com", Name: "  "},
		"roles": {Email: "other@example.com", Name: "Other", Roles: []domain.Role{"king"}},
	} {
		var fields domain.FieldErrors
		if _, err := a.Users.Add(ctx, admin, in); !errors.As(err, &fields) || fields[field] == "" {
			t.Errorf("a bad %s: %v", field, err)
		}
	}
	// Only the command line may choose someone's password for them.
	_, err = a.Users.Add(ctx, admin, users.Account{
		Email:    "other@example.com",
		Name:     "Other",
		Password: apptest.Password,
	})
	refused(t, "a password from the web", err)
}
