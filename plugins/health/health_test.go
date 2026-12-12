package health_test

import (
	"strconv"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"

	"github.com/tungstengo/tungsten/plugins/health"
)

func newApp(t *testing.T, env map[string]string) *laraveltest.Client {
	t.Helper()
	vars := map[string]string{
		"DATABASE_URL":     "sqlite::memory:",
		"QUEUE_CONNECTION": "database",
		"APP_KEY":          "base64:MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=",
	}
	for k, v := range env {
		vars[k] = v
	}
	return laraveltest.New(t, laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: []db.Migration{{Name: "0001_create_jobs_table", Run: queue.CreateTables}},
		Packages: []laravel.Package{admin.New(func(c *admin.Config) {
			c.CanAccess = func(*web.Request) error { return nil }
			c.Plugins = []admin.Plugin{health.New()}
		})},
	}, laraveltest.Env(vars), laraveltest.FakeDisk("local"), laraveltest.RefreshDatabase)
}

// The checks run on the page: the database, cache, disk and queue answer;
// the scheduler has never run until schedule:run does.
func TestTheChecks(t *testing.T) {
	client := newApp(t, nil).Freeze()
	page := client.GetJSON("/admin/api/pages/health").AssertOK()
	for i, want := range []struct{ check, status string }{
		{"Database", "ok"}, {"Cache", "ok"}, {"Storage", "ok"}, {"Queue", "ok"}, {"Scheduler", "fail"}, {"Production settings", "ok"},
	} {
		page.AssertJSONPath(jsonPath(i, "check"), want.check).AssertJSONPath(jsonPath(i, "status"), want.status)
	}

	client.Command("schedule:run").AssertSuccessful()
	client.GetJSON("/admin/api/pages/health").AssertOK().AssertJSONPath(jsonPath(4, "status"), "ok")
	client.Travel(5 * time.Minute)
	client.GetJSON("/admin/api/pages/health").AssertOK().AssertJSONPath(jsonPath(4, "status"), "fail")
}

// In production, debug mode and a plain http URL fail the settings check.
func TestProductionSettings(t *testing.T) {
	client := newApp(t, map[string]string{"APP_ENV": "production", "APP_DEBUG": "true", "APP_URL": "http://example.com"})
	client.GetJSON("/admin/api/pages/health").AssertOK().
		AssertJSONPath(jsonPath(5, "status"), "fail").
		AssertJSONPath(jsonPath(5, "detail"), "APP_DEBUG is on: error pages show messages and stacks to anyone; APP_URL is not https")
}

func jsonPath(row int, col string) string {
	return "blocks.1.rows." + strconv.Itoa(row) + "." + col
}
