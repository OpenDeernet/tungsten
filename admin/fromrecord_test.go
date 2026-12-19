package admin_test

import (
	"fmt"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/action"
	"github.com/tungstengo/tungsten/admin/field"
)

// Renamers opens "Rename" with the category's name, and keeps some of
// them out of reach: Hidden by its Query, Locked from the action, Secret
// from being viewed.
type Renamers struct{ Categories }

func (Renamers) Meta() admin.Meta {
	return admin.Meta{Slug: "categories", Label: "Categories", Icon: "tag"}
}

func (Renamers) Query(_ *web.Request, q *model.Builder[Category]) *model.Builder[Category] {
	return q.WhereNe("name", "Hidden")
}

func (Renamers) Can(_ *web.Request, op admin.Op, c *Category) error {
	switch {
	case c == nil:
		return nil
	case op == admin.OpAction && c.Name == "Locked":
		return auth.Deny("Locked.")
	case op == admin.OpView && c.Name == "Secret":
		return auth.Deny("Secret.")
	}
	return nil
}

func (Renamers) Actions() []action.Action {
	echo := func(_ *web.Request, in action.Input) (action.Result, error) {
		return action.Message("name=%q new=%q", in.Values.String("name"), in.Values.String("new_name")), nil
	}
	return []action.Action{
		action.Row("rename", "Rename").FromRecord().Form(
			field.Text("name").Label("Now").ReadOnly(),
			field.Text("new_name").Label("New name").Required(),
			field.Text("created_at").Label("Since").ReadOnly(),
		).Handle(echo),
		action.Row("plain", "Plain").Form(field.Text("name")).Handle(echo),
		action.Header("all", "All").FromRecord().Form(field.Text("name")).Handle(echo),
	}
}

// An action FromRecord opens with the record's values, for those who may
// run it on the record and view it, and the values it shows read-only are
// never taken back.
func TestAnActionOpensWithTheRecord(t *testing.T) {
	client := askApp(t, Renamers{}, Companies{})
	ids := map[string]int64{}
	for _, name := range []string{"Harbour", "Hidden", "Locked", "Secret"} {
		c := Category{Name: name}
		if err := model.Create(client.Context(), &c); err != nil {
			t.Fatal(err)
		}
		ids[name] = c.ID
	}
	values := func(action, name string) string {
		return fmt.Sprintf("/admin/api/r/categories/actions/%s/values/%d", action, ids[name])
	}

	client.GetJSON("/admin/api/schema").AssertOK().AssertSee(`"from_record":true`)
	client.GetJSON(values("rename", "Harbour")).AssertOK().
		AssertJSONPath("values.name", "Harbour").
		AssertJSONMissingPath("values.new_name"). // not a column
		AssertJSONMissingPath("values.id").
		AssertJSONMissingPath("values.updated_at")
	client.GetJSON(values("rename", "Hidden")).AssertNotFound()
	client.GetJSON(values("rename", "Locked")).AssertForbidden()
	client.GetJSON(values("rename", "Secret")).AssertForbidden()
	client.GetJSON(values("plain", "Harbour")).AssertNotFound()
	client.GetJSON(values("all", "Harbour")).AssertNotFound()
	client.GetJSON(values("nothing", "Harbour")).AssertNotFound()
	client.GetJSON("/admin/api/r/categories/actions/rename/values/x").AssertStatus(404)

	// What the form showed read-only does not come back to the handler.
	client.PostJSON("/admin/api/r/categories/actions/rename", map[string]any{
		"ids": []any{ids["Harbour"]}, "values": map[string]any{"name": "Taken over", "new_name": "Quay"},
	}).AssertOK().AssertJSONPath("message", `name="" new="Quay"`)
}
