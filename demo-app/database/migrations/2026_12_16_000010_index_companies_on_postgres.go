package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// indexCompaniesOnPostgres gives PostgreSQL the indexes its lists can walk.
//
// SQLite and MySQL read (deleted_at, created_at) in the list's order, as
// 000008 made it. PostgreSQL does not: it never takes "deleted_at is null"
// for a fixed value, so it read every live company to sort them, 400 ms for
// page 1 of 1,000,000. With the sort column first it reads 25 entries.
//
// SQLite must not get these: it would pick one of the filters' indexes,
// which start with deleted_at, and sort the whole table.
func indexCompaniesOnPostgres(ctx context.Context) error {
	if db.From(ctx).Dialect() != db.Postgres {
		return nil
	}
	return schema.Alter(ctx, "companies", func(table *schema.Blueprint) {
		for _, c := range []string{"created_at", "name", "min_order"} {
			table.DropIndex("companies_deleted_at_" + c + "_index")
			// The id and deleted_at let it answer from the index alone.
			table.Index(c, "id", "deleted_at")
		}
		table.Index("deleted_at", "employees") // the list's total
	})
}
