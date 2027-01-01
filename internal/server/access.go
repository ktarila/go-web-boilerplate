package server

import (
	"context"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

// noteAccess tells the Dev toolbar what a route asked for, and who came.
func noteAccess(ctx context.Context, needs string, allowed bool) {
	tracing.Access(ctx, func() tracing.Gate {
		g := tracing.Gate{Needs: needs, Who: "nobody signed in", Allowed: allowed}
		actor, ok := reqctx.Actor(ctx)
		if !ok {
			return g
		}
		g.Who, g.Holds = "user "+actor.UserID, names(actor.Roles)
		if actor.ImpersonatorID != "" {
			g.Who += ", impersonated by " + actor.ImpersonatorID
		}
		return g
	})
}

// needs says what a route asks for. It is worked out once for each route.
func needs(e route.Endpoint) string {
	switch {
	case e.Auth == route.AuthPublic:
		return "nothing: it is public"
	case len(e.Access) == 0:
		return "any signed-in user"
	}
	return "one of the roles " + strings.Join(names(e.Access), ", ")
}

func names(roles []domain.Role) []string {
	out := make([]string, 0, len(roles))
	for _, r := range roles {
		out = append(out, string(r))
	}
	return out
}
