package lg

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Total is one figure over a query's rows: Func is "sum" or "avg".
type Total struct {
	Func   string
	Column string
}

// Totals is the query that answers every total in one reading of query's
// rows. The framework's Sum and Avg take a query each, and each of those
// reads all the rows again.
func Totals[T any](ctx context.Context, query *model.Builder[T], totals []Total) (string, []any, error) {
	dialect := db.From(ctx).Dialect()
	table := Table[T](ctx)
	parts := make([]string, 0, len(totals))
	for _, t := range totals {
		name := t.Column
		if table != "" {
			name = table + "." + name
		}
		expr := quote(dialect, name)
		switch t.Func {
		case "sum": // of no rows: 0, as the framework's
			parts = append(parts, "coalesce(sum("+expr+"), 0)")
		case "avg":
			parts = append(parts, "avg("+expr+")")
		default:
			return "", nil, fmt.Errorf("lg: unknown total %q", t.Func)
		}
	}
	return query.Select().SelectRaw(strings.Join(parts, ", ")).ToSQL(ctx)
}

// RunTotals runs what Totals built and returns its n figures, nil for an
// average of no rows.
func RunTotals(ctx context.Context, sql string, args []any, n int) ([]*float64, error) {
	rows, err := db.From(ctx).QueryContext(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	values, into := make([]*float64, n), make([]any, n)
	for i := range values {
		into[i] = &values[i]
	}
	if rows.Next() {
		if err := rows.Scan(into...); err != nil {
			return nil, err
		}
	}
	return values, rows.Err()
}

// CountsBeforeLimit reports whether to count a text search's matches before
// reading them, rather than read them up to a limit. PostgreSQL plans a
// repeated query without its search text: it then guesses thousands of
// matches, expects a limit to be met early and gives up its parallel scan,
// 2.5 s where the count and the read without a limit take 0.8 s each.
func CountsBeforeLimit(ctx context.Context) bool {
	return db.From(ctx).Dialect() == db.Postgres
}
