package scaffold

import (
	"slices"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// What the templates ask.

// First is the field that names a record.
func (f feature) First() field { return f.Fields[0] }

// Rest is every field after the first.
func (f feature) Rest() []field { return f.Fields[1:] }

// columns is how many fields fit beside the first in a list, on a small laptop.
// The card cuts off what does not fit, and the buttons are at the end.
const columns = 4

// Columns are the fields with a column of their own.
func (f feature) Columns() []field { return f.short()[:min(columns, len(f.short()))] }

// Beneath are the fields without one, which are shown beneath the record's name.
func (f feature) Beneath() []field { return f.short()[min(columns, len(f.short())):] }

func (f feature) short() []field {
	return slices.DeleteFunc(slices.Clone(f.Rest()), func(x field) bool {
		return x.Type == LongText || x.Type == Files
	})
}

// OfType is the fields of a kind.
func (f feature) OfType(types ...Type) []field {
	return slices.DeleteFunc(slices.Clone(f.Fields), func(x field) bool {
		return !slices.Contains(types, x.Type)
	})
}

// Has reports whether a field is of a kind, given as it is in a spec.
func (f feature) Has(t string) bool { return len(f.OfType(Type(t))) > 0 }

// Texts are the fields that are typed as text, and searched.
func (f feature) Texts() []field { return f.OfType(Text, LongText) }

// Choices are the fields with a list to choose from, which also filter the list.
func (f feature) Choices() []field { return f.OfType(Chosen) }

// RequiredChoices are those without an empty one, which a new form still starts with.
func (f feature) RequiredChoices() []field {
	return slices.DeleteFunc(f.Choices(), field.Optional)
}

// Loose are the fields the form keeps in a type of its own, until they are sent.
func (f feature) Loose() []field { return append(f.RequiredChoices(), f.OfType(Files)...) }

// OneTitle is one of them as a person reads it: Purchase order.
func (f feature) OneTitle() string { return strings.ToUpper(f.OneWords[:1]) + f.OneWords[1:] }

// Sorted are the fields the list can be sorted by.
func (f feature) Sorted() []field {
	return slices.DeleteFunc(slices.Clone(f.Fields), func(x field) bool {
		return !x.Sortable()
	})
}

// Required are the fields that cannot be left out.
func (f feature) Required() []field {
	return slices.DeleteFunc(slices.Clone(f.Fields), func(x field) bool {
		return x.Type == YesNo || x.Optional()
	})
}

// OptionalOf reports whether a field of a kind may be left out.
func (f feature) OptionalOf(t string) bool {
	return slices.ContainsFunc(f.OfType(Type(t)), field.Optional)
}

// Everyone reports whether the whole of those signed in see the list.
func (f feature) Everyone() bool { return f.Spec.View == everyone }

// ViewRole and CreateRole are roles as Go names them.
func (f feature) ViewRole() string   { return roleInGo(f.Spec.View) }
func (f feature) CreateRole() string { return roleInGo(f.Spec.Create) }

// Edits and Deletes are who may change a record that is there.
func (f feature) Edits() rule   { return rule{who: f.Spec.Edit, create: f.Spec.Create, of: f} }
func (f feature) Deletes() rule { return rule{who: f.Spec.Delete, create: f.Spec.Create, of: f} }

// CanChange reports whether there is anything for a voter to answer.
func (f feature) CanChange() bool { return f.Edits().Can() || f.Deletes().Can() }

// UploadAccess are the roles that may upload a file: whoever adds a record, or edits one.
func (f feature) UploadAccess() []string {
	return inGo(fewest(append([]string{f.Spec.Create}, f.Edits().roles()...)))
}

// rule is who may do something to a record: nobody, its author, a role, or both.
type rule struct {
	who    string // as the spec says it
	create string // the role that adds one, which an author has to hold still
	of     feature
}

// Can reports whether anyone may.
func (r rule) Can() bool { return r.who != nobody && r.who != "" }

// Role is the role that may, or "".
func (r rule) Role() string {
	if !r.Can() || r.who == author {
		return ""
	}
	return strings.TrimPrefix(r.who, orAuthor)
}

// RoleInGo is Role as Go names it.
func (r rule) RoleInGo() string { return roleInGo(r.Role()) }

// Author reports whether an author may, with their own.
func (r rule) Author() bool { return r.who == author || strings.HasPrefix(r.who, orAuthor) }

// any reports whether someone with a role may, with another's.
func (r rule) any(role domain.Role) bool { return r.Role() != "" && holds(role, r.Role()) }

// Creator reports whether whoever added one may.
func (r rule) Creator() bool { return r.Author() || r.any(domain.Role(r.create)) }

func (r rule) roles() []string {
	var out []string
	if r.Author() {
		out = append(out, r.create)
	}
	if role := r.Role(); role != "" {
		out = append(out, role)
	}
	return fewest(out)
}

// Access are the roles that may call the route: the voter decides which record.
func (r rule) Access() []string { return inGo(r.roles()) }

// Words is the rule in words.
func (r rule) Words() string {
	switch {
	case !r.Can():
		return "nobody"
	case r.Role() == "":
		return "its author"
	case r.Author():
		return "its author or " + article(r.Role())
	}
	return article(r.Role())
}

// By is who the browser tests sign in as to do it.
func (r rule) By() string { return r.of.Sample(r.Role()) }

// Sample reports whether the account that adds one in the browser tests may: an admin
// who stands in for a role may do more than the role.
func (r rule) Sample() bool { return r.Author() || r.any(domain.Role(r.of.Creator())) }

// fewest leaves out a role that another of them implies.
func fewest(roles []string) []string {
	var out []string
	for i, role := range roles {
		implied := false
		for j, other := range roles {
			if i != j && holds(domain.Role(role), other) && (role != other || j < i) {
				implied = true
			}
		}
		if !implied {
			out = append(out, role)
		}
	}
	return out
}

func inGo(roles []string) []string {
	out := make([]string, len(roles))
	for i, role := range roles {
		out[i] = roleInGo(role)
	}
	return out
}

// WhoSees and WhoAdds say the rules in words.
func (f feature) WhoSees() string {
	if f.Everyone() {
		return "anyone signed in"
	}
	return article(f.Spec.View)
}

func (f feature) WhoAdds() string { return article(f.Spec.Create) }

// Sample is who the browser tests sign in as to do what a role may: its sample
// account, or the admin's where there is none.
func (f feature) Sample(role string) string {
	for _, p := range f.People {
		if p.Role == role && p.HasSample {
			return role
		}
	}
	return string(domain.RoleAdmin)
}

// Creator is who the browser tests add as.
func (f feature) Creator() string { return f.Sample(f.Spec.Create) }

func roleInGo(role string) string { return "domain.Role" + goName(role) }

// article puts a or an before a word.
func article(word string) string {
	if word != "" && strings.Contains("aeiou", word[:1]) {
		return "an " + word
	}
	return "a " + word
}

// A is article, for the templates.
func (f feature) A(word string) string { return article(word) }
