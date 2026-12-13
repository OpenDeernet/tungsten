package action_test

import (
	"testing"

	"github.com/tungstengo/tungsten/admin/action"
)

func TestValues(t *testing.T) {
	v := action.Values{"note": "hi", "count": float64(3), "notify": true, "empty": nil}
	if v.String("note") != "hi" || v.String("empty") != "" || v.String("missing") != "" || v.String("count") != "3" {
		t.Errorf("String: %q %q %q", v.String("note"), v.String("empty"), v.String("count"))
	}
	if n, ok := v.Float("count"); !ok || n != 3 {
		t.Errorf("Float(count) = %v, %v", n, ok)
	}
	if _, ok := v.Float("note"); ok {
		t.Error("Float(note) is ok")
	}
	if !v.Bool("notify") || v.Bool("note") || v.Bool("missing") {
		t.Error("Bool is wrong")
	}
}

func TestResults(t *testing.T) {
	if r := action.Message("%d published", 3); r.Message != "3 published" || r.Redirect != "" {
		t.Errorf("Message: %+v", r)
	}
	if r := action.Redirect("/orders/7"); r.Redirect != "/orders/7" || r.Message != "" {
		t.Errorf("Redirect: %+v", r)
	}
}
