package admin_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
)

type Rack struct {
	ID        int64
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Racks struct{ admin.Base[Rack] }

func (Racks) Meta() admin.Meta { return admin.Meta{Slug: "racks"} }

func (Racks) Table() []column.Column { return []column.Column{column.Text("name")} }

func (Racks) Form() []field.Field { return []field.Field{field.Text("name")} }

// A record a foreign key protects is refused with a sentence, not with a 500
// that quotes the SQL, from its own delete and from the bulk one.
func TestDeletingARecordInUse(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:    testDrivers,
		Migrations: testMigrations,
		Packages: []laravel.Package{admin.New(func(c *admin.Config) {
			c.CanAccess = allow
			c.Resources = []admin.Resource{Racks{}}
		})},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": testDatabaseURL()}), resetIDs, laraveltest.RefreshDatabase)
	used, free := Rack{Name: "Used"}, Rack{Name: "Free"}
	for _, s := range []*Rack{&used, &free} {
		if err := model.Create(client.Context(), s); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Table("books").Insert(client.Context(), db.Values{"rack_id": used.ID}); err != nil {
		t.Fatal(err)
	}

	one := client.DeleteJSON(recordURL("racks", used.ID))
	many := client.PostJSON("/admin/api/r/racks/actions/delete", map[string]any{"ids": []any{free.ID, used.ID}})
	for _, res := range []struct {
		status int
		body   string
	}{{one.Status, one.Body}, {many.Status, many.Body}} {
		if res.status != http.StatusUnprocessableEntity || !strings.Contains(res.body, "Other records still use") || strings.Contains(strings.ToLower(res.body), "constraint") {
			t.Errorf("deleting a record in use = %d %s", res.status, res.body)
		}
	}
	// The bulk delete is all or nothing.
	client.AssertDatabaseHas("racks", db.Values{"id": free.ID})
	client.DeleteJSON(recordURL("racks", free.ID)).AssertSuccessful()
}
