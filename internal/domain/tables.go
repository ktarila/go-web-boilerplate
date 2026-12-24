package domain

// Table is what a module decides about one of its tables, if a trigger
// announces its changes: who hears of them as they happen, and what the audit
// log calls a row. app.Tables gathers them, and a test compares them with the
// database, so a new table cannot be forgotten.
type Table struct {
	Name string
	// Label is one row of it to a person, such as "Web page"; "" if the audit
	// log never speaks of it.
	Label string
	Heard Audience
}

// Audience is who hears that a table has changed. They hear only that it did:
// a page then asks the API, where every permission applies. The zero Audience
// is nobody.
type Audience struct {
	everyone bool
	roles    []Role
	owner    string
}

// Everyone is anyone signed in, even with no roles.
var Everyone = Audience{everyone: true}

// Nobody hears.
var Nobody = Audience{}

// HeardBy is anyone with one of the roles.
func HeardBy(roles ...Role) Audience { return Audience{roles: roles} }

// AndOwner adds the person whose id the news carries. They hear it as topic,
// without the id.
func (a Audience) AndOwner(topic string) Audience {
	a.owner = topic
	return a
}

// Hears is the topic and id as the actor should have them; false if they
// should not.
func (t Table) Hears(a Actor, id string) (topic, heardID string, ok bool) {
	if t.Heard.owner != "" && a.UserID != "" && a.UserID == id {
		return t.Heard.owner, "", true
	}
	if t.Heard.everyone || (len(t.Heard.roles) > 0 && a.HasAny(t.Heard.roles)) {
		return t.Name, id, true
	}
	return "", "", false
}
