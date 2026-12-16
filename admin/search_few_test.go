package admin_test

import (
	"fmt"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/tungstengo/tungsten/admin"
)

// A search that finds little reads its matches first and orders those; one
// that finds much orders the table. Both must list the same way.
func TestASearchListsTheSameWayWithFewMatchesAndMany(t *testing.T) {
	client := newApp(t, allow)
	type row struct {
		Name          string
		City          string
		OwnerPassword string
		APIToken      string `db:"api_token"`
		Published     bool
		CreatedAt     time.Time
		UpdatedAt     time.Time
	}
	start := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	add := func(prefix string, n int) {
		t.Helper()
		for from := 0; from < n; from += 500 {
			rows := []row{}
			for i := from; i < min(n, from+500); i++ {
				at := start.Add(time.Duration(i*7%n) * time.Minute)
				rows = append(rows, row{fmt.Sprintf("%s %04d", prefix, i), "Bursa", "x", "x", true, at, at})
			}
			if _, err := db.Exec(client.Context(), "insert into companies (name, city, owner_password, api_token, published, created_at, updated_at) values ?",
				db.Rows(rows, "name", "city", "owner_password", "api_token", "published", "created_at", "updated_at")); err != nil {
				t.Fatal(err)
			}
		}
	}
	add("Few", 60)
	add("Most", 1000) // the last size read at once
	add("Many", 1001) // the first that is not

	for _, c := range []struct {
		prefix string
		n      int
	}{{"Few", 60}, {"Most", 1000}, {"Many", 1001}} {
		url := "/admin/api/r/companies?search=" + c.prefix + "&per_page=25"
		client.GetJSON(url+"&sort=-name").AssertOK().
			AssertJSONPath("total", c.n).
			AssertJSONPath("last_page", (c.n+24)/25).
			AssertJSONPath("sort", "-name").
			AssertJSONCount("data", 25).
			AssertJSONPath("data.0.name", fmt.Sprintf("%s %04d", c.prefix, c.n-1))
		client.GetJSON(url+"&sort=name&page=2").AssertOK().
			AssertJSONPath("current_page", 2).
			AssertJSONPath("data.0.name", c.prefix+" 0025").
			AssertJSONPath("data.24.name", c.prefix+" 0049")
	}
	// A page past the end is empty and still knows the total; a search
	// that finds nothing has one empty page.
	client.GetJSON("/admin/api/r/companies?search=Few&page=99").AssertOK().
		AssertJSONPath("total", 60).AssertJSONCount("data", 0)
	client.GetJSON("/admin/api/r/companies?search=nobody&sort=-name").AssertOK().
		AssertJSONPath("total", 0).AssertJSONPath("last_page", 1).
		AssertJSONPath("sort", "-name").AssertJSONCount("data", 0)
}

// The totals under the list cover the rows a search found, whether they
// came from the list's own lookup or from the table.
func TestASearchsTotalsCoverWhatItFound(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:    testDrivers,
		Migrations: testMigrations,
		Packages: []laravel.Package{admin.New(func(c *admin.Config) {
			c.CanAccess = allow
			c.Resources = []admin.Resource{SumCompanies{}}
		})},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": testDatabaseURL()}), resetIDs, laraveltest.RefreshDatabase)
	for i, name := range []string{"Ada one", "Ada two", "Bora"} {
		id := int64(10 * (i + 1))
		if err := model.Create(client.Context(), &Company{Name: name, City: "Bursa", CategoryID: &id}); err != nil {
			t.Fatal(err)
		}
	}
	client.GetJSON("/admin/api/r/companies?search=Ada&per_page=1").AssertOK().
		AssertJSONPath("total", 2).
		AssertJSONPath("summary.category_id.sum", 30).
		AssertJSONPath("summary.category_id.avg", 15)
}
