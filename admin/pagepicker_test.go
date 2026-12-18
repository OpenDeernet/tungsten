package admin_test

import (
	"fmt"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/action"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/page"
)

// Closed is a resource over categories that nobody may view.
type Closed struct{ Categories }

func (Closed) Meta() admin.Meta { return admin.Meta{Slug: "closed", Label: "Closed", Icon: "tag"} }

func (Closed) Can(*web.Request, admin.Op, *Category) error { return auth.Deny("Closed.") }

// A page form picks a record of a resource as a resource's form does: from
// that resource's records as its list shows them, for those who may see
// them, and only one of those is taken.
func TestAPageFormPicksARecord(t *testing.T) {
	var got action.Values
	open := true
	pg := page.New("stock", "Stock").Blocks(
		page.Form("restock", "Restock", func(_ *web.Request, in action.Input) (action.Result, error) {
			got = in.Values
			return action.Message("Restocked %s", in.Values.String("category_id")), nil
		}).With(
			field.BelongsTo("category_id", "categories").Display("name").Required(),
			field.Number("amount").Required(),
		),
		page.Form("peek", "Peek", func(*web.Request, action.Input) (action.Result, error) { return action.Result{}, nil }).With(
			field.BelongsTo("closed_id", "closed").Display("name"),
		),
	).Can(func(*web.Request) error { return auth.Allow(open) })
	client := laraveltest.New(t, laravel.Options{
		Drivers: testDrivers, Migrations: testMigrations,
		Packages: []laravel.Package{admin.New(func(c *admin.Config) {
			c.CanAccess = allow
			c.Resources = []admin.Resource{Renamers{}, Closed{}, Companies{}}
			c.Pages = []page.Page{pg}
		})},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": testDatabaseURL()}), resetIDs, laraveltest.RefreshDatabase)
	ids := map[string]int64{}
	for _, name := range []string{"Harbour", "Hidden", "Hill"} {
		c := Category{Name: name}
		if err := model.Create(client.Context(), &c); err != nil {
			t.Fatal(err)
		}
		ids[name] = c.ID
	}
	options := "/admin/api/pages/stock/forms/restock/options/category_id"

	client.GetJSON("/admin/api/schema").AssertOK().AssertJSONPath("pages.0.slug", "stock")
	client.GetJSON(options+"?q=H").AssertOK().
		AssertJSONCount("data", 2). // Hidden is out of the resource's Query
		AssertSee("Harbour").AssertSee("Hill").AssertDontSee("Hidden")
	client.GetJSON(fmt.Sprintf("%s?ids=%d", options, ids["Harbour"])).AssertOK().AssertJSONPath("data.0.label", "Harbour")
	client.GetJSON("/admin/api/pages/stock/forms/peek/options/closed_id").AssertForbidden()
	client.GetJSON("/admin/api/pages/stock/forms/restock/options/amount").AssertNotFound()
	client.GetJSON("/admin/api/pages/stock/forms/nothing/options/category_id").AssertNotFound()

	client.PostJSON("/admin/api/pages/stock/forms/restock", map[string]any{"category_id": fmt.Sprint(ids["Hidden"]), "amount": 3}).
		AssertStatus(422).AssertJSONPath("errors.category_id.0.rule", "exists")
	client.PostJSON("/admin/api/pages/stock/forms/restock", map[string]any{"category_id": fmt.Sprint(ids["Harbour"]), "amount": 3}).
		AssertOK().AssertJSONPath("message", fmt.Sprintf("Restocked %d", ids["Harbour"]))
	if got.String("category_id") != fmt.Sprint(ids["Harbour"]) {
		t.Errorf("the handler got %v", got)
	}

	open = false
	client.GetJSON(options + "?q=H").AssertForbidden()
}
