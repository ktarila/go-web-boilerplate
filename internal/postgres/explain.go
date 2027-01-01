package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

// Plan is how Postgres does a query, for the Dev toolbar.
type Plan struct {
	Text string `json:"text"` // as EXPLAIN prints it
	// Ran is whether the query was run again for real times. One that writes is not.
	Ran bool `json:"ran"`
	// Advice says of each table that is read from end to end whether an index would help.
	Advice []Advice `json:"advice"`
}

// Advice is about one table.
type Advice struct {
	Table string `json:"table"`
	Says  string `json:"says"`
	// Bad is that no index fits, so the query slows down as the table grows.
	Bad bool `json:"bad"`
}

// Explain asks Postgres how it does a query, in a transaction that cannot write and is always
// rolled back. It is only for the Dev toolbar.
func (d *DB) Explain(ctx context.Context, sql string, args []any) (Plan, error) {
	ctx = tracing.Quiet(ctx)
	out := Plan{Advice: []Advice{}}
	text, err := d.explain(ctx, "ANALYZE, BUFFERS", "", sql, args)
	if err == nil {
		out.Ran = true
	} else if text, err = d.explain(ctx, "COSTS", "", sql, args); err != nil {
		return out, err
	}
	out.Text = tracing.PlanWithoutSecrets(text, sql, args)

	// With few rows Postgres reads the whole table, index or not. So it is asked again with that
	// made dear, which shows whether an index fits.
	now, err := d.nodes(ctx, "", sql, args)
	if err != nil {
		return out, err
	}
	avoided, err := d.nodes(ctx, "SET LOCAL enable_seqscan = off", sql, args)
	if err != nil {
		return out, err
	}
	out.Advice = advise(now, avoided)
	for i, a := range out.Advice {
		out.Advice[i].Says = tracing.PlanWithoutSecrets(a.Says, sql, args)
	}
	return out, nil
}

// explain runs EXPLAIN with the options given, after a statement that sets it up, if any.
func (d *DB) explain(
	ctx context.Context,
	options, first, sql string,
	args []any,
) (string, error) {
	tx, err := d.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if first != "" {
		if _, err := tx.Exec(ctx, first); err != nil {
			return "", err
		}
	}
	rows, err := tx.Query(ctx, "EXPLAIN ("+options+") "+sql, args...)
	if err != nil {
		return "", err
	}
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	return strings.Join(lines, "\n"), err
}

// node is a part of a plan.
type node struct {
	Type   string `json:"Node Type"`
	Table  string `json:"Relation Name"`
	Index  string `json:"Index Name"`
	Cond   string `json:"Index Cond"`
	Filter string `json:"Filter"`
	Plans  []node `json:"Plans"`
}

// nodes is every part of the plan, in one list.
func (d *DB) nodes(ctx context.Context, first, sql string, args []any) ([]node, error) {
	text, err := d.explain(ctx, "FORMAT JSON", first, sql, args)
	if err != nil {
		return nil, err
	}
	var plans []struct{ Plan node }
	if err := json.Unmarshal([]byte(text), &plans); err != nil {
		return nil, fmt.Errorf("read the plan: %w", err)
	}
	var out []node
	var add func(n node)
	add = func(n node) {
		out = append(out, n)
		for _, p := range n.Plans {
			add(p)
		}
	}
	for _, p := range plans {
		add(p.Plan)
	}
	return out, nil
}

func advise(now, avoided []node) []Advice {
	out := []Advice{}
	for _, n := range now {
		if n.Type != "Seq Scan" ||
			slices.ContainsFunc(out, func(a Advice) bool { return a.Table == n.Table }) {
			continue
		}
		a := Advice{Table: n.Table}
		switch index := indexFor(n.Table, avoided); {
		case index != "":
			a.Says = "It reads every row now, as there are few. With more it can use " + index + "."
		case n.Filter != "":
			a.Says = "It reads every row, and no index fits " + n.Filter + "."
			a.Bad = true
		default:
			a.Says = "It reads every row, as the query asks for them all with these values."
		}
		out = append(out, a)
	}
	return out
}

// indexFor is the index that a plan looks a table up by, or "". A bitmap scan names the table
// and its index in two parts, so the part with the index has no table.
func indexFor(table string, plan []node) string {
	for i, n := range plan {
		if n.Table != table {
			continue
		}
		if n.Cond != "" {
			return n.Index
		}
		if n.Type == "Bitmap Heap Scan" {
			for _, under := range plan[i+1:] {
				if under.Cond != "" && under.Index != "" {
					return under.Index
				}
			}
		}
	}
	return ""
}

// AuditedColumns is the columns of the tables with an app.audit trigger, and whether the
// trigger hides them.
func (d *DB) AuditedColumns(ctx context.Context) ([]tracing.Column, error) {
	rows, err := d.pool.Query(tracing.Quiet(ctx), `
		SELECT c.relname::text, a.attname::text,
		       a.attname = ANY (string_to_array(
		           split_part(encode(t.tgargs, 'escape'), '\000', 2), ',')) AS hidden
		FROM pg_trigger t
		JOIN pg_class c ON c.oid = t.tgrelid
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped
		WHERE t.tgfoid = 'app.audit()'::regprocedure AND NOT t.tgisinternal`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[tracing.Column])
}
