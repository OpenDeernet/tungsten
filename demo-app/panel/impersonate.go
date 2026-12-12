package panel

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin/action"
	"github.com/tungstengo/tungsten/plugins/impersonate"

	"app/models"
)

// Impersonate lets an admin sign in as an editor or a viewer, to see the
// panel as they do; admins are not impersonated.
var Impersonate = impersonate.New[models.User]().Then("/admin").
	Allow(func(r *web.Request, target *models.User) error {
		return auth.Allow(models.CurrentUser(r).RoleOf() == models.RoleAdmin && target.RoleOf() != models.RoleAdmin)
	})

func (Users) Actions() []action.Action { return []action.Action{Impersonate.Action()} }
