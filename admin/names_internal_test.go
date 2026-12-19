package admin

import (
	"strings"
	"testing"

	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/widget"
)

// metaItems is a resource whose Meta the test sets.
type metaItems struct {
	editableItems
	meta Meta
}

func (m metaItems) Meta() Meta { return m.meta }

// wantErr reports whether err is nil when want is "", or names want.
func wantErr(t *testing.T, name string, err error, want string) {
	t.Helper()
	if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
		t.Errorf("%s: err = %v, want %q", name, err, want)
	}
}

// A sort or search column that is not on the model would fail the list in
// SQL when someone opens or searches it; the startup names it instead.
func TestMetaMustNameModelColumns(t *testing.T) {
	text := editableItems{table: []column.Column{column.Text("name")}}
	for name, c := range map[string]struct {
		meta Meta
		want string
	}{
		"columns":     {meta: Meta{Slug: "items", DefaultSort: "-name", Search: []string{"name", "id"}}},
		"none":        {meta: Meta{Slug: "items"}},
		"sort typo":   {meta: Meta{Slug: "items", DefaultSort: "-nmae"}, want: `DefaultSort "-nmae" of "items" is not a column of item`},
		"ascending":   {meta: Meta{Slug: "items", DefaultSort: "created_at"}, want: `DefaultSort "created_at" of "items"`},
		"search typo": {meta: Meta{Slug: "items", Search: []string{"name", "emial"}}, want: `Search column "emial" of "items" is not a column of item`},
	} {
		err := (&Panel{cfg: Config{Resources: []Resource{metaItems{editableItems: text, meta: c.meta}}}}).checkColumns()
		wantErr(t, name, err, c.want)
	}
}

// A Slug fills itself from another field of its form as the user types; a
// source that is not there would leave it empty.
func TestSlugSourceMustBeAField(t *testing.T) {
	for name, c := range map[string]struct {
		form []field.Field
		want string
	}{
		"source":    {form: []field.Field{field.Text("name"), field.Slug("slug", "name")}},
		"no source": {form: []field.Field{field.Text("name"), field.Slug("slug", "")}},
		"typo":      {form: []field.Field{field.Text("name"), field.Slug("slug", "nmae")}, want: `Slug field slug of "items" is made from "nmae", which is not a field of its form`},
	} {
		err := (&Panel{cfg: Config{Resources: []Resource{editableItems{table: []column.Column{column.Text("name")}, form: c.form}}}}).checkForms()
		wantErr(t, name, err, c.want)
	}
}

// Fields that wait for each other would never be shown.
func TestConditionsDoNotGoInACircle(t *testing.T) {
	for name, c := range map[string]struct {
		form []field.Field
		want string
	}{
		"chain":  {form: []field.Field{field.Text("name").VisibleWhen("b", "x"), field.Text("b").VisibleWhen("c", "x"), field.Text("c")}},
		"circle": {form: []field.Field{field.Text("name").VisibleWhen("b", "x"), field.Text("b").VisibleWhen("name", "x")}, want: "waits for it in turn"},
		"itself": {form: []field.Field{field.Text("name").VisibleWhen("name", "x")}, want: "waits for it in turn"},
	} {
		wantErr(t, name, checkConditions(editableItems{}, c.form), c.want)
	}
}

// A Repeater titles each item with one of its sub-fields; any other name
// would leave every item untitled.
func TestItemLabelMustBeASubField(t *testing.T) {
	items := field.Repeater("branches").Schema(field.Text("city"), field.Text("phone"))
	wantErr(t, "sub-field", checkRepeater("items", items.ItemLabel("city")), "")
	wantErr(t, "none", checkRepeater("items", items), "")
	wantErr(t, "typo", checkRepeater("items", items.ItemLabel("ctiy")), `Repeater branches of "items" titles its items with "ctiy", which is not one of its sub-fields`)
}

// Count reads created_at for its trend and CountPerDay the column it names;
// a model without it would fail the widget on the dashboard.
func TestWidgetColumnsMustBeModelColumns(t *testing.T) {
	res := editableItems{table: []column.Column{column.Text("name")}}
	for name, c := range map[string]struct {
		w    widget.Widget
		want string
	}{
		"per day":         {w: widget.CountPerDay("Items", "items", "name", 7)},
		"per day typo":    {w: widget.CountPerDay("Items", "items", "craeted_at", 7), want: `widget "Items" reads craeted_at of "items", which is not a column of item`},
		"count, no dates": {w: widget.Count("Items", "items"), want: `widget "Items" reads created_at of "items", which is not a column of item`},
	} {
		p := &Panel{cfg: Config{Resources: []Resource{res}, Widgets: []widget.Widget{c.w}}, bySlug: map[string]Resource{"items": res}}
		wantErr(t, name, p.checkWidgets(), c.want)
	}
}
