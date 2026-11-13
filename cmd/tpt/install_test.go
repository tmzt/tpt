package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// installHome makes a temporary HOME holding the canonical rules at
// ~/src/rules/rules/CRITICAL_RULES.md, and returns it with that path.
func installHome(t *testing.T) (home, canonical string) {
	t.Helper()
	home = t.TempDir()
	canonical = filepath.Join(home, "src", "rules", "rules", "CRITICAL_RULES.md")
	if err := os.MkdirAll(filepath.Dir(canonical), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(canonical, []byte("# rules\n\none\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return home, canonical
}

func installed(home string) string {
	return filepath.Join(home, ".claude", "rules", "CRITICAL_RULES.md")
}

func linkOf(t *testing.T, p string) string {
	t.Helper()
	to, err := os.Readlink(p)
	if err != nil {
		t.Fatalf("%s is not a symlink: %v", p, err)
	}
	return to
}

func TestInstallLinksWhenAbsent(t *testing.T) {
	home, canonical := installHome(t)
	code, out, _ := tptHome(t, home, home, "install", "--dry-run")
	if code != 0 || !strings.Contains(out, "would be linked") {
		t.Fatalf("dry run: exit %d: %s", code, out)
	}
	if _, err := os.Lstat(installed(home)); err == nil {
		t.Fatal("dry run changed something")
	}
	if code, out, _ = tptHome(t, home, home, "install"); code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	if linkOf(t, installed(home)) != canonical {
		t.Fatal("not linked to the canonical copy")
	}
	// Run again: already that symlink.
	code, out, _ = tptHome(t, home, home, "install")
	if code != 0 || !strings.Contains(out, "already a symlink") {
		t.Fatalf("again: exit %d: %s", code, out)
	}
}

func TestInstallRenamesIdenticalFile(t *testing.T) {
	home, canonical := installHome(t)
	data, _ := os.ReadFile(canonical)
	if err := os.MkdirAll(filepath.Dir(installed(home)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installed(home), data, 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := tptHome(t, home, home, "install")
	if code != 0 || !strings.Contains(out, "renamed to CRITICAL_RULES.md.pre-install") {
		t.Fatalf("exit %d: %s", code, out)
	}
	if linkOf(t, installed(home)) != canonical {
		t.Fatal("not linked")
	}
	if aside, err := os.ReadFile(installed(home) + ".pre-install"); err != nil || string(aside) != string(data) {
		t.Fatalf("aside: %q, %v", aside, err)
	}
}

func TestInstallRefusesDifferingFile(t *testing.T) {
	home, _ := installHome(t)
	if err := os.MkdirAll(filepath.Dir(installed(home)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installed(home), []byte("# rules\n\none\nan older two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := tptHome(t, home, home, "install")
	if code != 0 || !strings.Contains(out, "warning: your Claude configuration is not using the current rules: ~/.claude/rules/CRITICAL_RULES.md is different from") ||
		!strings.Contains(out, "-two\n+an older two\n") {
		t.Fatalf("exit %d: %s", code, out)
	}
	// --strict turns the warning into exit 1.
	if code, out, _ = tptHome(t, home, home, "install", "--strict"); code != exitProblem || !strings.Contains(out, "warning: ") {
		t.Fatalf("--strict: exit %d: %s", code, out)
	}
	if data, _ := os.ReadFile(installed(home)); string(data) != "# rules\n\none\nan older two\n" {
		t.Fatal("the differing file was changed")
	}
}

func TestInstallWarnsWhenAsideIsInTheWay(t *testing.T) {
	home, canonical := installHome(t)
	data, _ := os.ReadFile(canonical)
	if err := os.MkdirAll(filepath.Dir(installed(home)), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{installed(home), installed(home) + ".pre-install"} {
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	code, out, _ := tptHome(t, home, home, "install")
	if code != 0 || !strings.Contains(out, "warning: not linked: ") || !strings.Contains(out, "CRITICAL_RULES.md.pre-install is in the way") {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestInstallSourceMustExist(t *testing.T) {
	home := t.TempDir()
	if code, _, _ := tptHome(t, home, home, "install"); code != exitEnv {
		t.Fatalf("exit %d", code)
	}
}

func TestInstallSkill(t *testing.T) {
	home := t.TempDir()
	skill := filepath.Join(home, ".claude", "skills", "tpt")
	embedded, err := os.ReadFile(filepath.Join("..", "..", "skills", "tpt", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	// From any directory, not only tpt's repository.
	anywhere := t.TempDir()
	code, out, _ := tptHome(t, anywhere, home, "install", "--skill", "--dry-run")
	if code != 0 || !strings.Contains(out, "SKILL.md would be written from this tpt's skill") {
		t.Fatalf("dry run: exit %d: %s", code, out)
	}
	if _, err := os.Lstat(skill); err == nil {
		t.Fatal("dry run changed something")
	}
	code, out, _ = tptHome(t, anywhere, home, "install", "--skill")
	if code != 0 || !strings.Contains(out, "SKILL.md written from this tpt's skill") {
		t.Fatalf("exit %d: %s", code, out)
	}
	if got, _ := os.ReadFile(filepath.Join(skill, "SKILL.md")); string(got) != string(embedded) {
		t.Fatal("the written SKILL.md is not the embedded skill")
	}
	if _, err := os.Lstat(installed(home)); err == nil {
		t.Fatal("--skill also linked the rules")
	}
	code, out, _ = tptHome(t, anywhere, home, "install", "--skill")
	if code != 0 || !strings.Contains(out, "already holds this tpt's skill\n") {
		t.Fatalf("again: exit %d: %s", code, out)
	}
	// A differing SKILL.md, from an older tpt or edited by hand: a warning.
	if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("old skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = tptHome(t, anywhere, home, "install", "--skill")
	if code != 0 || !strings.Contains(out, "warning: Claude Code is not using this tpt's skill: ~/.claude/skills/tpt is holding a SKILL.md different from this tpt's skill") ||
		!strings.Contains(out, "+old skill\n") {
		t.Fatalf("differs: exit %d: %s", code, out)
	}
	if code, _, _ = tptHome(t, anywhere, home, "install", "--skill", "--strict"); code != exitProblem {
		t.Fatalf("--strict: exit %d", code)
	}
	if got, _ := os.ReadFile(filepath.Join(skill, "SKILL.md")); string(got) != "old skill\n" {
		t.Fatal("the differing SKILL.md was changed")
	}
}

func TestInstallSkillKeepsALinkToACheckout(t *testing.T) {
	home := t.TempDir()
	repoSkill, err := filepath.Abs(filepath.Join("..", "..", "skills", "tpt"))
	if err != nil {
		t.Fatal(err)
	}
	skill := filepath.Join(home, ".claude", "skills", "tpt")
	if err := os.MkdirAll(filepath.Dir(skill), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(repoSkill, skill); err != nil {
		t.Fatal(err)
	}
	code, out, _ := tptHome(t, t.TempDir(), home, "install", "--skill")
	if code != 0 || !strings.Contains(out, "(a symlink to "+repoSkill+"): already holds this tpt's skill\n") {
		t.Fatalf("exit %d: %s", code, out)
	}
	if linkOf(t, skill) != repoSkill {
		t.Fatal("the link was changed")
	}
}

func TestSkillNamesOnlyRealCommands(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "skills", "tpt", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		for _, field := range strings.Split(line, "`") {
			if !strings.HasPrefix(field, "tpt ") {
				continue
			}
			words := strings.Fields(field)[1:]
			for len(words) > 0 && strings.HasPrefix(words[0], "-") {
				words = words[2:] // -C <dir>
			}
			name := words[0]
			if groups[name] && len(words) > 1 {
				name += " " + words[1]
			}
			if _, ok := commands[name]; !ok {
				t.Errorf("SKILL.md names %q, which is not a command", field)
			}
		}
	}
}
