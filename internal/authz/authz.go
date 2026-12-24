// Package authz answers "may this person do this to that?", as Symfony's
// voters do. What a whole kind of person may do is the route's Access; a
// voter is for questions about one record.
package authz

import "github.com/ktarila/go-web-boilerplate/internal/domain"

// Action is what someone wants to do, such as "user.deactivate".
type Action string

// Answer is a voter's answer. The zero Answer refuses.
type Answer struct {
	granted bool
	reason  string
}

// Grant allows it.
var Grant = Answer{granted: true}

// Deny refuses it, with a reason meant for the person, or "" for none.
func Deny(reason string) Answer { return Answer{reason: reason} }

// Voter answers for one kind of record, T. It only looks at what it is given,
// so it needs no database to test. An action it does not know, it denies.
type Voter[T any] struct {
	vote func(actor domain.Actor, action Action, record T) Answer
}

// NewVoter makes a voter of a module's Vote function.
func NewVoter[T any](vote func(domain.Actor, Action, T) Answer) Voter[T] { return Voter[T]{vote} }

// Check is nil if the voter grants it, and otherwise why not: its reason, or
// domain.ErrForbidden when it gives none.
func (v Voter[T]) Check(actor domain.Actor, action Action, record T) error {
	switch a := v.vote(actor, action, record); {
	case a.granted:
		return nil
	case a.reason != "":
		return domain.Rule(a.reason)
	}
	return domain.ErrForbidden
}

// Can is Check as a yes or no, for showing or hiding a button.
func (v Voter[T]) Can(actor domain.Actor, action Action, record T) bool {
	return v.Check(actor, action, record) == nil
}
