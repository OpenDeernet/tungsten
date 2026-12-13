package page_test

import (
	"testing"

	"github.com/tungstengo/tungsten/admin/page"
)

func TestBlockSpecs(t *testing.T) {
	if s := page.Form("send", "Send", nil).Confirm().Spec(); s.Confirm != "Run this?" {
		t.Errorf("default confirm: %q", s.Confirm)
	}
	if s := page.Form("send", "Send", nil).Confirm("Send the mail?").Description("To everyone").Spec(); s.Confirm != "Send the mail?" || s.Description != "To everyone" {
		t.Errorf("confirm, description: %+v", s)
	}
	if s := page.Markdown("x").EmptyText("Nothing yet").Half().Spec(); s.Empty != "Nothing yet" || !s.Half {
		t.Errorf("empty, half: %+v", s)
	}
	if s := page.New("tools", "Tools").Description("Handy things").Group("System").Spec(); s.Description != "Handy things" || s.Group != "System" || s.Slug != "tools" {
		t.Errorf("page: %+v", s)
	}
}
