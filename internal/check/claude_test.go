package check

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func codes(r *Report) []string {
	out := []string{}
	for _, p := range r.Problems {
		if p.Severity != Warning {
			return []string{"not a warning: " + p.Code}
		}
		out = append(out, p.Code)
	}
	return out
}

func write(t *testing.T, p, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestClaudeWarnings(t *testing.T) {
	home := t.TempDir()
	canonical := filepath.Join(home, "src", "rules", "rules", "CRITICAL_RULES.md")
	target := filepath.Join(home, ".claude", "rules", "CRITICAL_RULES.md")
	skill := filepath.Join(home, ".claude", "skills", "tpt", "SKILL.md")

	// No canonical checkout: nothing to say.
	if got := codes(Claude(home)); len(got) != 0 {
		t.Fatalf("no checkout: %v", got)
	}
	if got := codes(Claude("")); len(got) != 0 {
		t.Fatalf("no HOME: %v", got)
	}

	write(t, canonical, "# rules\n")
	steps := []struct {
		name  string
		setup func()
		want  []string
	}{
		{"nothing installed", func() {}, []string{"CLAUDE_RULES_MISSING", "CLAUDE_SKILL_MISSING"}},
		{"an older copy", func() { write(t, target, "# old rules\n") }, []string{"CLAUDE_RULES_STALE", "CLAUDE_SKILL_MISSING"}},
		{"an identical copy", func() { write(t, target, "# rules\n") }, []string{"CLAUDE_RULES_COPY", "CLAUDE_SKILL_MISSING"}},
		{"linked, with the skill", func() {
			os.Remove(target)
			if err := os.Symlink(canonical, target); err != nil {
				t.Fatal(err)
			}
			write(t, skill, "---\nname: tpt\n---\n")
		}, []string{}},
		{"a dangling link", func() { os.Remove(target); os.Symlink(canonical+".x", target) }, []string{"CLAUDE_RULES_MISSING"}},
	}
	for _, s := range steps {
		s.setup()
		if got := codes(Claude(home)); !reflect.DeepEqual(got, s.want) {
			t.Fatalf("%s: got %v, want %v", s.name, got, s.want)
		}
	}
}
