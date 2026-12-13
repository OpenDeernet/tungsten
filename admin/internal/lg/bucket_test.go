package lg_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"

	"github.com/tungstengo/tungsten/admin/internal/lg"
)

// testContext is a context with a database: SQLite in memory, or the server
// ADMIN_TEST_DATABASE_URL names, as CI sets for PostgreSQL and MySQL.
func testContext(t *testing.T) context.Context {
	t.Helper()
	url := os.Getenv("ADMIN_TEST_DATABASE_URL")
	if url == "" {
		url = "sqlite::memory:"
	}
	client := laraveltest.New(t, laravel.Options{Drivers: []db.Driver{sqlite.Driver, postgres.Driver, mysql.Driver}},
		laraveltest.Env(map[string]string{"DATABASE_URL": url}))
	return client.Context()
}

// TimeBucket runs on the database: each stored UTC time, moved by the
// offset, lands in the right day, week (from Monday) and month.
func TestTimeBucket(t *testing.T) {
	ctx := testContext(t)
	stamp := func(s string) string {
		switch db.From(ctx).Dialect() {
		case db.Postgres:
			return "CAST('" + s + "' AS timestamp)"
		case db.MySQL, db.MariaDB:
			return "CAST('" + s + "' AS DATETIME)"
		}
		return "'" + s + "'"
	}
	cases := []struct {
		at     string
		offset int
		unit   string
		want   string
	}{
		{"2026-12-13 10:00:00", 0, "day", "2026-12-13"},
		// 23:30 UTC is the next day in Istanbul (+3h), and still the same
		// day in New York (-5h).
		{"2026-12-13 23:30:00", 180, "day", "2026-12-14"},
		{"2026-12-14 02:00:00", -300, "day", "2026-12-13"},
		// 13 December 2026 is a Sunday: its week starts Monday the 7th.
		{"2026-12-13 10:00:00", 0, "week", "2026-12-07"},
		{"2026-12-14 00:00:00", 0, "week", "2026-12-14"},
		{"2026-12-13 22:00:00", 180, "week", "2026-12-14"},
		{"2026-12-31 23:00:00", 0, "month", "2026-12"},
		{"2026-12-31 23:00:00", 180, "month", "2027-01"},
	}
	for _, c := range cases {
		expr := lg.TimeBucket(ctx, "t", c.unit, c.offset)
		query := fmt.Sprintf("select %s as b from (select %s as t) as x", expr, stamp(c.at))
		row, err := db.SelectOne[struct{ B string }](ctx, query)
		if err != nil {
			t.Fatalf("%s %s %+d: %v\n%s", c.unit, c.at, c.offset, err, query)
		}
		if row.B != c.want {
			t.Errorf("%s of %s at %+d minutes = %q, want %q", c.unit, c.at, c.offset, row.B, c.want)
		}
	}
}
