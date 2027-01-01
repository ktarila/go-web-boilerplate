package tracing

import "testing"

func TestShortNames(t *testing.T) {
	for function, want := range map[string]string{
		module + "internal/users.(*Users).Add.func1":       "users.Users.Add",
		module + "internal/users.(*Users).Add.func1.2":     "users.Users.Add",
		module + "internal/server/api.Handlers.addUser-fm": "api.Handlers.addUser",
		module + "internal/authz.Voter[...].Check":         "authz.Voter.Check",
		module + "internal/jobs.(*Queue).Run.gowrap1":      "jobs.Queue.Run",
		module + "internal/exports.List[...].func1-range1": "exports.List",
		module + "internal/users.Vote":                     "users.Vote",
	} {
		if got := placeOf(function, "x.go", 1).short(); got != want {
			t.Errorf("%s is %q, not %q", function, got, want)
		}
	}
}
