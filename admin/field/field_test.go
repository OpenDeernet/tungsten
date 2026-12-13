package field_test

import (
	"testing"

	"github.com/tungstengo/tungsten/admin/field"
)

// A map's options come sorted by label, then value, so the form shows them
// in the same order on every load.
func TestOptionsFromAMap(t *testing.T) {
	for range 20 {
		opts := field.Select("city").Options(map[string]string{"b": "Same", "a": "Same", "z": "Ankara"}).Spec().Options
		if len(opts) != 3 || opts[0].Value != "z" || opts[1].Value != "a" || opts[2].Value != "b" {
			t.Fatalf("options = %+v", opts)
		}
	}
}

func TestOptionsFromASliceAndOptions(t *testing.T) {
	opts := field.Select("size").Options([]string{"S", "M"}).Spec().Options
	if len(opts) != 2 || opts[0] != (field.Option{Value: "S", Label: "S"}) {
		t.Fatalf("options = %+v", opts)
	}

	// The field keeps its own copy: changing the caller's slice later does
	// not change the form.
	given := []field.Option{{Value: 1, Label: "One"}}
	f := field.Select("n").Options(given)
	given[0].Label = "Changed"
	if f.Spec().Options[0].Label != "One" {
		t.Fatal("the field shares the caller's slice")
	}
}

func TestOptionsOfAnotherTypePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Options([]int) did not panic")
		}
	}()
	field.Select("n").Options([]int{1})
}

func TestFieldSpecs(t *testing.T) {
	checks := []struct {
		f    field.Field
		ok   func(field.Spec) bool
		what string
	}{
		{field.DateTime("starts_at"), func(s field.Spec) bool { return s.Type == "datetime" && s.Label == "Starts at" }, "datetime"},
		{field.Hidden("tenant"), func(s field.Spec) bool { return s.Type == "hidden" }, "hidden"},
		{field.Repeater("branches").MinItems(1).MaxItems(5).AddLabel("Add branch").Schema(field.Text("name")),
			func(s field.Spec) bool {
				return s.MinItems == 1 && s.MaxItems == 5 && s.AddLabel == "Add branch" && len(s.Fields) == 1
			}, "repeater"},
		{field.KeyValue("hours").Labels("Day", "Hours"), func(s field.Spec) bool { return s.KeyLabel == "Day" && s.ValueLabel == "Hours" }, "key value labels"},
		{field.Text("name").Help("Shown on the site").Placeholder("Acme"), func(s field.Spec) bool {
			return s.Help == "Shown on the site" && s.Placeholder == "Acme"
		}, "help, placeholder"},
		{field.Select("city").Searchable(), func(s field.Spec) bool { return s.Searchable }, "searchable"},
		{field.BelongsTo("category_id", "categories").Display("title"), func(s field.Spec) bool {
			return s.Resource == "categories" && s.Display == "title" && s.Searchable && s.Label == "Category"
		}, "belongs to"},
		{field.Text("code").Required().Min(2).Max(8).Unique("companies", "code"), func(s field.Spec) bool {
			return s.Rules.Required && *s.Rules.Min == 2 && *s.Rules.Max == 8 && s.Rules.Unique == "companies.code"
		}, "rules"},
	}
	for _, c := range checks {
		if !c.ok(c.f.Spec()) {
			t.Errorf("%s: %+v", c.what, c.f.Spec())
		}
	}
	if field.Text("code").Regex(`^[A-Z]+$`).Pattern().MatchString("abc") {
		t.Error("Regex pattern matched lower case")
	}
}
