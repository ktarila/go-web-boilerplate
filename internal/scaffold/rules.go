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
		return x.Type == LongText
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

// ViewRole, CreateRole and DeleteRole are roles as Go names them; DeleteRole is
// as the spec does, or "" when only an author deletes, or nobody.
func (f feature) ViewRole() string   { return roleInGo(f.Spec.View) }
func (f feature) CreateRole() string { return roleInGo(f.Spec.Create) }
func (f feature) DeleteRole() string {
	if f.Spec.Delete == nobody || f.Spec.Delete == author {
		return ""
	}
	return strings.TrimPrefix(f.Spec.Delete, orAuthor)
}

// DeleteRoleInGo is DeleteRole as Go names it.
func (f feature) DeleteRoleInGo() string { return roleInGo(f.DeleteRole()) }

// CanDelete reports whether anyone can.
func (f feature) CanDelete() bool { return f.Spec.Delete != nobody }

// AuthorDeletes reports whether an author can delete their own.
func (f feature) AuthorDeletes() bool {
	return f.Spec.Delete == author || strings.HasPrefix(f.Spec.Delete, orAuthor)
}

// CreatorDeletes reports whether whoever added one can delete it.
func (f feature) CreatorDeletes() bool {
	return f.AuthorDeletes() || f.CanDelete() && holds(domain.Role(f.Spec.Create), f.DeleteRole())
}

// DeleteAccess are the roles that may call the route: the voter decides which
// record. A role that another here implies is not repeated.
func (f feature) DeleteAccess() []string {
	var roles []string
	if role := f.DeleteRole(); role != "" {
		roles = append(roles, role)
	}
	if f.AuthorDeletes() {
		if len(roles) > 0 && holds(domain.Role(roles[0]), f.Spec.Create) {
			roles = nil
		}
		if len(roles) == 0 || !holds(domain.Role(f.Spec.Create), roles[0]) {
			roles = append([]string{f.Spec.Create}, roles...)
		}
	}
	for i, r := range roles {
		roles[i] = roleInGo(r)
	}
	return roles
}

// WhoSees, WhoAdds and WhoDeletes say the rules in words.
func (f feature) WhoSees() string {
	if f.Everyone() {
		return "anyone signed in"
	}
	return article(f.Spec.View)
}

func (f feature) WhoAdds() string { return article(f.Spec.Create) }

func (f feature) WhoDeletes() string {
	switch {
	case !f.CanDelete():
		return "nobody"
	case f.DeleteRole() == "":
		return "its author"
	case f.AuthorDeletes():
		return "its author or " + article(f.DeleteRole())
	}
	return article(f.DeleteRole())
}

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

// Creator and Deleter are who the browser tests add and delete as.
func (f feature) Creator() string { return f.Sample(f.Spec.Create) }
func (f feature) Deleter() string { return f.Sample(f.DeleteRole()) }

// SampleDeletes reports whether the account that adds one in the browser tests can
// delete it: an admin who stands in for a role may do more than the role.
func (f feature) SampleDeletes() bool {
	return f.AuthorDeletes() || f.CanDelete() && holds(domain.Role(f.Creator()), f.DeleteRole())
}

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
