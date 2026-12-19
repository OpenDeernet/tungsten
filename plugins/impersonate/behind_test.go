package impersonate_test

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
)

var _ admin.Standin = imp

// What an admin changes while signed in as a customer is logged under the
// admin's name as well; what either changes as themselves under their own.
func TestTheLogNamesWhoIsBehindTheChange(t *testing.T) {
	client, ids := newAppOf(t, func(c *admin.Config) {
		c.CanAccess = func(r *web.Request) error { return auth.Allow(auth.User[User](r) != nil) }
		c.User = func(r *web.Request) admin.UserInfo { return admin.UserInfo{Name: auth.User[User](r).Name} }
		c.Profile = admin.Profile[User]()
		c.ActivityLog = true
	}, nil)
	rename := func(name string) {
		t.Helper()
		client.PatchJSON("/admin/api/profile", map[string]any{"name": name}).AssertOK()
	}
	signIn(t, client, "ada@example.com")
	client.PostJSON("/admin/api/r/users/actions/impersonate", map[string]any{"ids": []any{ids["cem@example.com"]}}).AssertOK()
	rename("Cem Changed")
	client.GetJSON("/admin/api/activity").AssertJSONPath("data.0.action", "profile").AssertJSONPath("data.0.user_name", "Ada Admin → Cem Customer")

	client.PostJSON("/impersonate/stop", nil)
	rename("Ada Again")
	client.GetJSON("/admin/api/activity").AssertJSONPath("data.0.user_name", "Ada Admin")
}
