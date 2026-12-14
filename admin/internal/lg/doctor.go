package lg

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// PendingMigrations lists the migrations among these that have not run on
// ctx's database.
func PendingMigrations(ctx context.Context, migrations []db.Migration) ([]string, error) {
	statuses, err := db.Migrator{DB: db.From(ctx), Migrations: migrations}.Status(ctx)
	if err != nil {
		return nil, err
	}
	var pending []string
	for _, s := range statuses {
		if s.Registered && s.Batch == 0 {
			pending = append(pending, s.Name)
		}
	}
	return pending, nil
}

// TableColumns is the set of columns table has on ctx's database, and
// whether the table exists.
func TableColumns(ctx context.Context, table string) (map[string]bool, bool, error) {
	exists, err := schema.HasTable(ctx, table)
	if err != nil || !exists {
		return nil, false, err
	}
	columns, err := schema.Columns(ctx, table)
	if err != nil {
		return nil, true, err
	}
	out := make(map[string]bool, len(columns))
	for _, c := range columns {
		out[c.Name] = true
	}
	return out, true, nil
}
