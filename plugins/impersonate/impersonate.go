// Package impersonate lets support staff sign in as one of the app's
// users, from the panel, to see what that user sees, and go back to their
// own account with one click.
//
//	imp := impersonate.New[models.User]()
//	c.Plugins = []admin.Plugin{imp}
//
// and, on the app's users resource, the row action that starts it:
//
//	func (Users) Actions() []action.Action { return []action.Action{imp.Action()} }
//
// Every start and return is logged at warning level, with both users'
// IDs. While it lasts the panel shows a banner with "Back to my account";
// the app's own pages can show one too, with Active and StopPath.
package impersonate

import (
	"fmt"
	"log/slog"
	"net/http"
	"reflect"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/action"
)

// Name is the plugin's name.
const Name = "impersonate"

// StopPath is where a POST ends an impersonation and signs the user who
// started it back in. It is an app route, outside the panel, so it works
// for a user the panel does not let in; the web group's CSRF check covers
// it.
const StopPath = "/impersonate/stop"

// sessionKey holds the ID of the user who started the impersonation.
const sessionKey = "impersonate.by"

// Plugin is the impersonation. Build it with New, for the app's user type.
type Plugin[U auth.Authenticatable] struct {
	allow func(r *web.Request, target *U) error
	then  string
	label func(*U) string
	path  string
}

// New returns the impersonation for users of type U. By default only the
// super role may start one (admin.Super: everyone the panel lets in when
// roles are off), the impersonated user lands on the app's home page, and
// is named by their Name or Email field.
func New[U auth.Authenticatable]() *Plugin[U] {
	return &Plugin[U]{
		allow: func(r *web.Request, _ *U) error { return admin.Super(r) },
		then:  "/",
		label: defaultLabel[U],
		path:  "/admin",
	}
}

// Allow decides who may sign in as whom, on top of the panel's rules. Use
// it to keep your admins from being impersonated:
//
//	imp.Allow(func(r *web.Request, target *models.User) error {
//		return auth.Allow(models.CurrentUser(r).IsAdmin && !target.IsAdmin)
//	})
func (p *Plugin[U]) Allow(allow func(r *web.Request, target *U) error) *Plugin[U] {
	p.allow = allow
	return p
}

// Then sets where the impersonated user lands, a path on this site: "/"
// unless set, or the panel's path for users who may use it.
func (p *Plugin[U]) Then(path string) *Plugin[U] {
	p.then = path
	return p
}

// Label sets how a user is named in the banner.
func (p *Plugin[U]) Label(label func(*U) string) *Plugin[U] {
	p.label = label
	return p
}

// Name is "impersonate".
func (*Plugin[U]) Name() string { return Name }

// Register adds the banner and the return route.
func (p *Plugin[U]) Register(r *admin.Registry) error {
	p.path = r.Path()
	r.Banner(p.banner)
	if app := r.App(); app != nil {
		app.Web(func(route *routing.Router, _ *config.Config) {
			route.Post(StopPath, p.stop).Name("impersonate.stop")
		})
	}
	return nil
}

// Active reports whether r's user is being impersonated, for the app's
// own layout:
//
//	{{if impersonating}}<form method="post" action="/impersonate/stop">{{csrfField}}<button>Back to my account</button></form>{{end}}
func Active(r *web.Request) bool {
	if !r.HasSession() {
		return false
	}
	by, ok := r.Session().Value[string](sessionKey)
	return ok && by != ""
}

// Action is the row action to add to the app's users resource: "Sign in
// as", one user at a time.
func (p *Plugin[U]) Action() action.Action {
	return action.Row("impersonate", "Sign in as").
		Confirm("Sign in as this user? You will see the app as they do, until you go back to your own account.").
		Handle(p.start)
}

func (p *Plugin[U]) start(r *web.Request, in action.Input) (action.Result, error) {
	if Active(r) {
		return action.Result{}, auth.Deny("You are signed in as someone else already: go back to your own account first.")
	}
	if len(in.IDs) != 1 {
		return action.Result{}, auth.Deny("Sign in as one user at a time.")
	}
	by := auth.ID(r)
	target, err := model.Query[U]().WhereEq("id", in.IDs[0]).First(r)
	if err != nil {
		return action.Result{}, err
	}
	if target.AuthIdentifier() == by {
		return action.Result{}, auth.Deny("That is you.")
	}
	if err := p.allow(r, &target); err != nil {
		return action.Result{}, err
	}
	if err := auth.Login(r, &target, false); err != nil {
		return action.Result{}, err
	}
	r.Session().Put(sessionKey, by)
	// The user who started it showed their own code to reach the panel.
	admin.PassedTwoFactor(r)
	slog.WarnContext(r, "impersonation started", "by", by, "as", target.AuthIdentifier())
	return action.Redirect(p.then), nil
}

// stop signs back in the user who started the impersonation.
func (p *Plugin[U]) stop(r *web.Request) *web.Response {
	by, ok := r.Session().Value[string](sessionKey)
	if !ok || by == "" {
		return p.answer(r, "/")
	}
	as := auth.ID(r)
	original, err := model.Query[U]().WhereEq("id", by).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &original, false); err != nil {
		return web.Fail(err)
	}
	r.Session().Forget(sessionKey)
	admin.PassedTwoFactor(r)
	slog.WarnContext(r, "impersonation ended", "by", by, "as", as)
	return p.answer(r, p.path)
}

// answer sends a fetch the redirect as JSON, as the panel's banner reads
// it, and a form post a redirect.
func (p *Plugin[U]) answer(r *web.Request, to string) *web.Response {
	if r.Header.Get("Accept") == "application/json" {
		return web.JSON(map[string]string{"redirect": to})
	}
	return web.Redirect(to).WithStatus(http.StatusSeeOther)
}

func (p *Plugin[U]) banner(r *web.Request) *admin.Banner {
	if !Active(r) {
		return nil
	}
	user := auth.User[U](r)
	name := "another user"
	if user != nil {
		name = p.label(user)
	}
	return &admin.Banner{Text: fmt.Sprintf("You are signed in as %s.", name), Button: "Back to my account", Post: StopPath}
}

// defaultLabel names a user by a Name or Email field, else by their ID.
func defaultLabel[U auth.Authenticatable](u *U) string {
	v := reflect.ValueOf(u).Elem()
	if v.Kind() == reflect.Struct {
		for _, f := range []string{"Name", "Email"} {
			if fv := v.FieldByName(f); fv.IsValid() && fv.Kind() == reflect.String && fv.String() != "" {
				return fv.String()
			}
		}
	}
	return "user " + (*u).AuthIdentifier()
}
