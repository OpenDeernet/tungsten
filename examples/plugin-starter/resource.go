package announcements

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/filter"
)

// Announcement is a row of the plugin's table. Fields map to columns in
// snake case, as Laravel for Go maps them.
type Announcement struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName is the plugin's own table.
func (Announcement) TableName() string { return table }

// Announcements is the resource: a list, a form and a record page at
// /admin/r/announcements. A plugin's resource is checked at startup like
// the app's, and answers to roles, tenancy, search and the activity log.
type Announcements struct {
	admin.Base[Announcement]
	can func(*web.Request) error
}

func (Announcements) Meta() admin.Meta {
	return admin.Meta{Slug: "announcements", Label: "Announcements", Singular: "announcement", Group: "Team", Icon: "megaphone", DefaultSort: "-created_at"}
}

func (Announcements) Table() []column.Column {
	return []column.Column{
		column.Text("title").Label("Title").Searchable().Sortable(),
		column.Badge("published").Label("Status").Map(map[any]string{true: "Published", false: "Draft"}).Tones(map[any]string{true: "positive", false: "neutral"}),
		column.Date("created_at").Label("Written").Since().Sortable(),
	}
}

func (Announcements) Form() []field.Field {
	return []field.Field{
		field.Text("title").Label("Title").Required().Max(160),
		field.Markdown("body").Label("Text").Required(),
		field.Toggle("published").Label("Published"),
	}
}

func (Announcements) Filters() []filter.Filter {
	return []filter.Filter{filter.Boolean("published").Label("Published")}
}

// Can runs before every operation, after the panel's own rules (roles,
// tenancy). The option set on the plugin narrows who may manage them.
func (a Announcements) Can(r *web.Request, _ admin.Op, _ *Announcement) error {
	if a.can != nil {
		return a.can(r)
	}
	return nil
}

// published returns the newest published announcements, at most n.
func published(ctx context.Context, n int) ([]Announcement, error) {
	return model.Query[Announcement]().WhereEq("published", true).OrderByDesc("created_at").OrderByDesc("id").Limit(n).Get(ctx)
}
