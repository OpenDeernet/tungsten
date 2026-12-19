package admin

import (
	"strings"
	"testing"

	"github.com/tungstengo/tungsten/admin/field"
)

// A field settings cannot keep stops the app, with what to do instead.
func TestSettingsRefuseFieldsTheyCannotKeep(t *testing.T) {
	for want, f := range map[string]field.Field{
		"media":           field.Media("x"),
		"file":            field.File("x"),
		"belongs_to_many": field.BelongsToMany("x", "users"),
		"shared":          field.Tags("x").Shared(),
		".env":            field.Password("x"),
	} {
		p := &Panel{cfg: Config{Settings: []field.Field{field.Text("site"), f}}}
		if err := p.checkSettings(); err == nil || !strings.Contains(err.Error(), `"x"`) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
	p := &Panel{cfg: Config{Settings: []field.Field{field.Section("Site"), field.Text("site"), field.Tags("words"), field.Repeater("links").Schema(field.Text("url"))}}}
	if err := p.checkSettings(); err != nil {
		t.Error(err)
	}
}
