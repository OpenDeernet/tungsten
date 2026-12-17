package admin_test

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/field"
)

// openRoutes are the panel's addresses a guest may ask for. A new one
// belongs here only if it must work for someone who is not signed in.
var openRoutes = []string{
	"admin.assets", "admin.login", "admin.login.store", "admin.logout", "admin.login.two_factor",
	"admin.password.forgot", "password.reset", "admin.password.email", "admin.password.check", "admin.password.update",
	"admin.plugin.assets",
}

// newEverythingApp is a panel with every feature on, and its routes.
func newEverythingApp(t *testing.T) (*laraveltest.Client, []web.Route) {
	t.Helper()
	var router *routing.Router
	client := laraveltest.New(t, laravel.Options{
		Drivers:    testDrivers,
		Migrations: testMigrations,
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[User]{})
			// The panel's own checks are what is tried here, not the app's.
			m.Remove(middleware.ValidateCSRFToken{})
		},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { router = route }},
		Packages: []laravel.Package{admin.New(func(c *admin.Config) {
			c.CanAccess = func(r *web.Request) error { return auth.Allow(auth.User[User](r) != nil) }
			c.Resources = []admin.Resource{Companies{}, Categories{}}
			c.ActivityLog, c.Notifications, c.SavedViews, c.Dashboards = true, true, true, true
			c.Settings = []field.Field{field.Text("site_name")}
			c.Profile = admin.Profile[User]()
			c.TwoFactor = admin.TwoFactor[User]()
			c.PasswordReset = admin.PasswordReset[User]()
			c.Plugins = []admin.Plugin{blogPlugin{name: "blog", setting: "blog_per_page"}}
		})},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": testDatabaseURL()}), resetIDs, laraveltest.RefreshDatabase)

	var routes []web.Route
	for _, r := range router.Routes() {
		if r.URI == "/admin" || strings.HasPrefix(r.URI, "/admin/") {
			routes = append(routes, r)
		}
	}
	if len(routes) < 50 {
		t.Fatalf("only %d of the panel's routes found", len(routes))
	}
	return client, routes
}

var routeParam = regexp.MustCompile(`\{[^}]*\}`)

func ask(client *laraveltest.Client, method, path string) *webtest.Response {
	body := map[string]any{}
	switch method {
	case http.MethodPost:
		return client.PostJSON(path, body)
	case http.MethodPut:
		return client.PutJSON(path, body)
	case http.MethodPatch:
		return client.PatchJSON(path, body)
	case http.MethodDelete:
		return client.DeleteJSON(path)
	}
	return client.GetJSON(path)
}

// Every address of the panel but the few above is closed to a guest, also
// one added tomorrow.
func TestEveryRouteIsClosedToGuests(t *testing.T) {
	client, routes := newEverythingApp(t)
	for _, r := range routes {
		if slices.Contains(openRoutes, r.Name) {
			continue
		}
		path := routeParam.ReplaceAllString(r.URI, "1")
		res := ask(client, r.Methods[0], path)
		if res.Status != http.StatusUnauthorized {
			t.Errorf("%s %s (%s) answers a guest %d: %.120s", r.Methods[0], path, r.Name, res.Status, res.Body)
		}
	}
}

// Every write refuses a request another site sent, whoever is signed in and
// whatever the app took out of its own middleware; sign-in included. Every
// answer carries the headers.
func TestEveryWriteRefusesAnotherSite(t *testing.T) {
	client, routes := newEverythingApp(t)
	u := User{Name: "Ada", Email: "ada@example.com", Password: "x"}
	if err := model.Create(client.Context(), &u); err != nil {
		t.Fatal(err)
	}
	ada := client.ActingAs(&u).WithHeader("Sec-Fetch-Site", "cross-site")
	writes := 0
	for _, r := range routes {
		if r.Name == "admin.assets" || r.Name == "admin.plugin.assets" {
			continue
		}
		path := routeParam.ReplaceAllString(r.URI, "1")
		res := ask(ada, r.Methods[0], path)
		for name, want := range map[string]string{"X-Content-Type-Options": "nosniff", "X-Frame-Options": "SAMEORIGIN", "Referrer-Policy": "same-origin"} {
			if got := res.Header.Get(name); got != want {
				t.Errorf("%s %s: %s is %q, want %q", r.Methods[0], path, name, got, want)
			}
		}
		if strings.HasPrefix(path, "/admin/api/") && res.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s %s may be cached", r.Methods[0], path)
		}
		if r.Methods[0] == http.MethodGet || r.Methods[0] == http.MethodHead {
			continue
		}
		writes++
		if res.Status != http.StatusForbidden || res.Header.Get("X-CSRF-Error") != "token-mismatch" {
			t.Errorf("%s %s takes a write from another site: %d %.120s", r.Methods[0], path, res.Status, res.Body)
		}
	}
	if writes < 20 {
		t.Errorf("%d writes tried, want them all", writes)
	}
}
