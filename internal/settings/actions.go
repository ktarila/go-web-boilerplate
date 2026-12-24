package settings

// The module's actions: what the web server, the command line and the
// app ask of it.

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// List is every setting. Admins only.
func (s *Settings) List(ctx context.Context, actor domain.Actor) ([]Current, error) {
	if !actor.Is(domain.RoleAdmin) {
		return nil, domain.ErrForbidden
	}
	var out []Current
	err := s.db.Read(ctx, func(q *store.Queries) error {
		values, err := s.load(ctx, q)
		for _, d := range s.all {
			v, changed := values[d.Key]
			if !changed {
				v = d.fallback
			}
			out = append(out, Current{
				d.Key,
				d.Area,
				d.Label,
				d.Help,
				d.Kind,
				d.Min,
				d.Max,
				v,
				d.fallback,
				changed,
			})
		}
		return err
	})
	return out, err
}

// Save changes settings: all of them, or none if any is wrong. A null value
// puts a setting back to its default. Admins only.
func (s *Settings) Save(
	ctx context.Context,
	actor domain.Actor,
	changes map[string]json.RawMessage,
) error {
	if !actor.Is(domain.RoleAdmin) {
		return domain.ErrForbidden
	}
	wrong, parsed := domain.FieldErrors{}, map[string]any{}
	for key, raw := range changes {
		d, ok := s.find(key)
		switch {
		case !ok:
			wrong[key] = "There is no such setting."
		case bytes.Equal(bytes.TrimSpace(raw), []byte("null")):
			parsed[key] = d.fallback
		default:
			v, err := d.parse(raw)
			if err != nil {
				wrong[key] = err.Error()
			}
			parsed[key] = v
		}
	}
	if err := wrong.Err(); err != nil {
		return err
	}
	return s.db.InTx(ctx, actor, func(q *store.Queries) error {
		for key, v := range parsed {
			var err error
			if d, _ := s.find(key); reflect.DeepEqual(v, d.fallback) {
				err = q.DeleteSetting(ctx, key)
			} else {
				var raw []byte
				if raw, err = json.Marshal(v); err == nil {
					err = q.SetSetting(ctx, store.SetSettingParams{Key: key, Value: raw})
				}
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
}
