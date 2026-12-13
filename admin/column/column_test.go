package column_test

import (
	"testing"

	"github.com/tungstengo/tungsten/admin/column"
)

func TestHumanize(t *testing.T) {
	for name, want := range map[string]string{
		"name":         "Name",
		"category_id":  "Category",
		"created_at":   "Created at",
		"ürün_adı":     "Ürün adı",
		"_id":          "_id",
		"":             "",
		"çalışma_saat": "Çalışma saat",
	} {
		if got := column.Humanize(name); got != want {
			t.Errorf("Humanize(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestMinorDigits(t *testing.T) {
	for code, want := range map[string]int{"EUR": 2, "try": 2, "JPY": 0, "krw": 0, "KWD": 3, "bhd": 3, "": 2} {
		if got := column.MinorDigits(code); got != want {
			t.Errorf("MinorDigits(%q) = %d, want %d", code, got, want)
		}
	}
}

// Every builder lands in the spec the panel sends.
func TestColumnSpecs(t *testing.T) {
	checks := []struct {
		col  column.Column
		ok   func(column.Spec) bool
		what string
	}{
		{column.Image("logo").Disk("s3"), func(s column.Spec) bool { return s.Type == "image" && s.Disk == "s3" }, "image disk"},
		{column.Image("logo"), func(s column.Spec) bool { return s.Disk == "public" }, "image default disk"},
		{column.Color("brand"), func(s column.Spec) bool { return s.Type == "color" && s.Label == "Brand" }, "color"},
		{column.Markdown("body"), func(s column.Spec) bool { return s.Type == "markdown" }, "markdown"},
		{column.Toggle("live"), func(s column.Spec) bool { return s.Type == "toggle" }, "toggle"},
		{column.Boolean("live"), func(s column.Spec) bool { return s.Type == "boolean" }, "boolean"},
		{column.Date("seen_at").Since(), func(s column.Spec) bool { return s.Type == "date" && s.Since }, "since"},
		{column.Text("cost").HiddenByDefault(), func(s column.Spec) bool { return s.Hidden }, "hidden"},
		{column.Money("price").Currency("eur"), func(s column.Spec) bool { return s.Currency == "EUR" }, "currency upper-cased"},
		{column.Badge("live").Map(map[any]string{true: "Live", 0: "Off"}), func(s column.Spec) bool {
			return s.Map["true"] == "Live" && s.Map["0"] == "Off"
		}, "map keys as text"},
		{column.Text("name").Label("Title").Sortable().Searchable(), func(s column.Spec) bool {
			return s.Label == "Title" && s.Sortable && s.Searchable
		}, "label, sortable, searchable"},
	}
	for _, c := range checks {
		if !c.ok(c.col.Spec()) {
			t.Errorf("%s: %+v", c.what, c.col.Spec())
		}
	}
}
