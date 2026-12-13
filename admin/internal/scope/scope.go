// Package scope carries, in a panel request's context, the way to read the
// rows of a resource that the user may see: for widgets, which the panel
// imports and so cannot import the panel.
package scope

import (
	"context"
	"errors"

	"go.laravel.com/web"
)

// Rows returns the SQL and bindings of the rows of the resource with the
// given slug that r's user may see, as its list shows them: the resource's
// Query, tenant and Can applied. It goes inside another query as a subquery.
type Rows func(r *web.Request, resource string) (string, []any, error)

type key struct{}

// With is ctx carrying rows.
func With(ctx context.Context, rows Rows) context.Context {
	return context.WithValue(ctx, key{}, rows)
}

// ErrOutside is the error of a resource widget used outside the panel.
var ErrOutside = errors.New("a resource widget runs only inside the panel")

// Of is the Rows ctx carries.
func Of(ctx context.Context) (Rows, error) {
	rows, ok := ctx.Value(key{}).(Rows)
	if !ok {
		return nil, ErrOutside
	}
	return rows, nil
}
