package admin

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"

	"go.laravel.com/console"
)

func TestSkillsCommandCopiesAndListsTheSkill(t *testing.T) {
	t.Chdir(t.TempDir())
	agents := "# App\n\n## Skills\n\n- `writing-laravel-go-apps` — Go style.\n"
	if err := os.WriteFile("AGENTS.md", []byte(agents), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(force bool) error {
		var out bytes.Buffer
		return (&skillsCommand{dir: ".agents/skills", force: force}).Run(context.Background(), console.New(strings.NewReader(""), &out, &out))
	}

	if err := run(false); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(".agents/skills/admin-panel/SKILL.md"); err != nil || !bytes.Equal(b, skill) {
		t.Fatalf("the skill was not copied: %v", err)
	}
	listed, _ := os.ReadFile("AGENTS.md")
	if !strings.HasPrefix(string(listed), agents) || strings.Count(string(listed), "`admin-panel`") != 1 {
		t.Fatalf("AGENTS.md:\n%s", listed)
	}

	// A copy is kept unless forced; forcing lists it once still.
	if err := run(false); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Errorf("a second copy without --force: %v", err)
	}
	if err := run(true); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile("AGENTS.md"); !bytes.Equal(again, listed) {
		t.Errorf("--force listed it again:\n%s", again)
	}
}
