package domain

import "slices"

// Role is what an account may broadly do: security.yaml's ROLE_ADMIN and the
// rest. What a person may do to one record is a voter's question, not a role's.
type Role string

const (
	RoleAdmin  Role = "admin"  // users, settings, jobs, emails and the audit log
	RoleEditor Role = "editor" // the public website
	RoleAgent  Role = "agent"  // answers tickets
	RoleMember Role = "member" // opens tickets
)

// Roles is every role. A new one also needs adding to the check on
// users.roles, in a migration.
var Roles = []Role{RoleAdmin, RoleEditor, RoleAgent, RoleMember}

// implied is the hierarchy, as role_hierarchy is in Symfony: a holder of the
// first role may do all the others may.
var implied = map[Role][]Role{
	RoleAdmin:  {RoleEditor, RoleAgent, RoleMember},
	RoleEditor: {RoleMember},
	RoleAgent:  {RoleMember},
}

// Expand adds the roles that roles imply.
func Expand(roles []Role) []Role {
	out := slices.Clone(roles)
	for _, r := range roles {
		for _, also := range implied[r] {
			if !slices.Contains(out, also) {
				out = append(out, also)
			}
		}
	}
	return out
}

// ParseRole is the role with that name.
func ParseRole(name string) (Role, bool) {
	r := Role(name)
	return r, slices.Contains(Roles, r)
}
