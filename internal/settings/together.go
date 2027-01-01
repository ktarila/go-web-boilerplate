package settings

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/ktarila/go-web-boilerplate/internal/store"
)

type togetherKey struct{}

// Together reads all the settings in one query. With the context it returns, Get does not ask
// the database: for what reads several of them, or reads them for each of many people. Use
// it within one transaction, as a change made later is not seen.
func Together(ctx context.Context, q *store.Queries) (context.Context, error) {
	rows, err := q.ListSettings(ctx)
	if err != nil {
		return ctx, err
	}
	saved := make(map[string]json.RawMessage, len(rows))
	for _, r := range rows {
		saved[r.Key] = r.Value
	}
	return context.WithValue(ctx, togetherKey{}, saved), nil
}

// saved is what an admin has set for a key, or pgx.ErrNoRows.
func saved(ctx context.Context, q *store.Queries, key string) (json.RawMessage, error) {
	if all, ok := ctx.Value(togetherKey{}).(map[string]json.RawMessage); ok {
		if raw, ok := all[key]; ok {
			return raw, nil
		}
		return nil, pgx.ErrNoRows
	}
	return q.GetSetting(ctx, key)
}
