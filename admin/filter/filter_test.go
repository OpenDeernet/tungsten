package filter_test

import (
	"testing"

	"github.com/tungstengo/tungsten/admin/filter"
)

func TestSelectOptions(t *testing.T) {
	for range 20 {
		opts := filter.Select("city").Options(map[string]string{"b": "Same", "a": "Same", "z": "Ankara"}).Spec().Options
		if len(opts) != 3 || opts[0].Value != "z" || opts[1].Value != "a" || opts[2].Value != "b" {
			t.Fatalf("options = %+v", opts)
		}
	}
	if opts := filter.Select("size").Options([]string{"S"}).Spec().Options; len(opts) != 1 || opts[0].Label != "S" {
		t.Fatalf("options = %+v", opts)
	}
	given := []filter.Option{{Value: "x", Label: "X"}}
	f := filter.Select("x").Options(given)
	given[0].Label = "Changed"
	if f.Spec().Options[0].Label != "X" {
		t.Fatal("the filter shares the caller's slice")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("Options(42) did not panic")
		}
	}()
	filter.Select("x").Options(42)
}

func TestFilterSpecs(t *testing.T) {
	if s := filter.BelongsTo("category_id", "categories").Label("Type").Display("title").Spec(); s.Label != "Type" || s.Display != "title" || s.Resource != "categories" {
		t.Errorf("belongs to: %+v", s)
	}
	if s := filter.Boolean("live").Labels("Live", "Draft").Spec(); s.TrueLabel != "Live" || s.FalseLabel != "Draft" {
		t.Errorf("boolean labels: %+v", s)
	}
	if s := filter.Tags("tags").Spec(); s.Shared != "tags" {
		t.Errorf("tags pool: %+v", s)
	}
	if s := filter.Tags("tags", "amenities").Spec(); s.Shared != "amenities" {
		t.Errorf("tags named pool: %+v", s)
	}
}
