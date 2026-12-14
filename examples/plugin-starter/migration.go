package announcements

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// table is the plugin's own table. Name tables after the plugin, so they
// do not clash with the app's.
const table = "announcements"

// migrations run with the app's own `migrate`. Once released, a migration
// is never edited or renamed: a change is a new migration, so apps that
// ran the old one upgrade without losing data.
var migrations = []db.Migration{
	{Name: "2026_12_15_000000_create_announcements_table", Run: createTable},
}

func createTable(ctx context.Context) error {
	return schema.Create(ctx, table, func(t *schema.Blueprint) {
		t.ID()
		t.String("title")
		t.Text("body")
		t.Boolean("published").Default(false).Index()
		t.Timestamps()
	})
}
