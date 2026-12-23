// Package authz answers "may this person do this to that?", as Symfony's
// voters do. What a whole kind of person may do is the route's Access; a
// voter is for questions about one record.
package authz

import "github.com/ktarila/go-web-boilerplate/internal/domain"

// Action is what someone wants to do, such as "user.deactivate".
type Action string

// Answer is one voter's answer.
type Answer struct {
	granted bool
	denied  bool
	reason  string
}

// Abstain is the answer of a voter the question is not for.
var Abstain = Answer{}

// Grant allows it.
var Grant = Answer{granted: true}

// Deny refuses it, with a reason meant for the person.
func Deny(reason string) Answer { return Answer{denied: true, reason: reason} }

// Voter answers for one kind of record. It only looks at what it is given,
// so it needs no database to test.
type Voter func(actor domain.Actor, action Action, subject any) Answer

// Decider asks every voter.
type Decider struct{ voters []Voter }

// NewDecider takes every voter in the app.
func NewDecider(voters ...Voter) *Decider { return &Decider{voters} }

// Check is nil if one voter grants it. Otherwise it is refused, also when
// every voter abstains: a question nobody recognises is never a yes.
func (d *Decider) Check(actor domain.Actor, action Action, subject any) error {
	err := domain.ErrForbidden
	for _, vote := range d.voters {
		a := vote(actor, action, subject)
		if a.granted {
			return nil
		}
		if a.denied && a.reason != "" {
			err = domain.Rule(a.reason)
		}
	}
	return err
}

// Can is Check as a yes or no, for showing or hiding a button.
func (d *Decider) Can(actor domain.Actor, action Action, subject any) bool {
	return d.Check(actor, action, subject) == nil
}
