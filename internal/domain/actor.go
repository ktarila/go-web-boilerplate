package domain

import "slices"

// Source is how a change came about.
type Source string

const (
	SourceWeb Source = "web"
	SourceCLI Source = "cli"
	SourceJob Source = "job"
	// SourceVisitor is someone not signed in, resetting a password say.
	SourceVisitor Source = "visitor"
)

// Actor is who, or what, is doing something. The zero Actor is nobody, and
// nobody may not change anything (postgres.DB.InTx refuses it).
type Actor struct {
	Source Source
	// UserID is the user acting; empty for a command or a job.
	UserID string
	// ImpersonatorID is the admin behind the user while impersonating. They
	// may do all the user can; both names go in the audit log.
	ImpersonatorID string
	// SessionID is the web session; empty for a command or a job.
	SessionID string
	// Label names the actor when there is no user: the operating-system user
	// of a command, the kind of a job.
	Label string
	// Roles includes the ones held by implication (see Expand).
	Roles []Role
}

// Visitor is the actor for a request from someone not signed in.
var Visitor = Actor{Source: SourceVisitor, Label: "not signed in"}

// Web is the actor for a person using the app.
func Web(userID string, roles []Role) Actor {
	return Actor{Source: SourceWeb, UserID: userID, Roles: Expand(roles)}
}

// Command is the actor for a command run by the operating-system user.
func Command(osUser string) Actor { return Actor{Source: SourceCLI, Label: osUser} }

// Job is the actor for background work.
func Job(kind string) Actor { return Actor{Source: SourceJob, Label: kind} }

// Known reports whether the actor says who it is.
func (a Actor) Known() bool {
	switch a.Source {
	case SourceWeb:
		return a.UserID != ""
	case SourceCLI, SourceJob, SourceVisitor:
		return a.Label != ""
	}
	return false
}

// HasAny reports whether the actor holds one of the roles.
func (a Actor) HasAny(roles []Role) bool {
	return slices.ContainsFunc(roles, func(r Role) bool { return slices.Contains(a.Roles, r) })
}

// Is reports whether the actor may do what role may. The command line and
// background jobs may do anything: whoever runs them has the server already.
func (a Actor) Is(role Role) bool {
	return a.Source == SourceCLI || a.Source == SourceJob || slices.Contains(a.Roles, role)
}

// IsSelf reports whether a user is the person acting, or the admin behind them while they are
// signed in as somebody else. A rule of "never their own" asks this, so that an admin cannot
// get round it by impersonating.
func (a Actor) IsSelf(userID string) bool {
	return userID != "" && (userID == a.UserID || userID == a.ImpersonatorID)
}
