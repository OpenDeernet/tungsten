package admin_test

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"github.com/tungstengo/tungsten/admin"
)

func TestDemoAccountsShowOnlyWhenSet(t *testing.T) {
	// A real app: no accounts on the sign-in page.
	newAuthApp(t).Get("/admin/login").AssertOK().AssertDontSee("data-demo")

	demo := laraveltest.New(t, laravel.Options{
		Drivers:    testDrivers,
		Migrations: testMigrations,
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(auth.Session[User]{}) },
		Packages: []laravel.Package{admin.New(func(c *admin.Config) {
			c.CanAccess = allow
			c.Resources = []admin.Resource{Companies{}, Categories{}}
			c.DemoAccounts = []admin.DemoAccount{{Label: "Manager", Email: "manager@example.com", Password: "password"}}
		})},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": testDatabaseURL()}), resetIDs, laraveltest.RefreshDatabase)
	demo.Get("/admin/login").AssertOK().
		AssertSee(`data-demo="[{&#34;label&#34;:&#34;Manager&#34;,&#34;email&#34;:&#34;manager@example.com&#34;,&#34;password&#34;:&#34;password&#34;}]"`)
}

// An app with no authentication guard on its web routes could sign no one
// in: the sign-in page and the sign-in say what to add.
func TestThePanelNamesAMissingAuthGuard(t *testing.T) {
	client := newApp(t, nil)
	client.Get("/admin/login").AssertServerError()
	client.PostJSON("/admin/api/login", map[string]any{"email": "a@example.com", "password": "x"}).AssertServerError()
}
