package admin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// admin:resource sends the developer to the file that lists the resources:
// the installer's panel.go when there is one.
func TestRegisterHint(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "panel")
	if got := registerHint(dir, "Products"); got != "panel.Products{} to admin.Config.Resources in bootstrap/app.go" {
		t.Errorf("without panel.go: %q", got)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "panel.go"), []byte("c.Resources = []admin.Resource{Users{}}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := registerHint(dir, "Products"); !strings.HasPrefix(got, "Products{} to c.Resources in ") || !strings.HasSuffix(got, "panel/panel.go") {
		t.Errorf("with panel.go: %q", got)
	}
}
