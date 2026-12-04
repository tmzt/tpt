package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func init() {
	readOnlyCommands = append(readOnlyCommands,
		[]string{"check"},
		[]string{"check", "--json"},
		[]string{"changes", "list"},
		[]string{"changes", "list", "--json", "--since", "2026-10-25"},
	)
}

func TestCheckPassesOnThisRepository(t *testing.T) {
	code, out, stderr := tpt(t, filepath.Join("..", ".."), "check")
	if code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, stderr)
	}
}

func TestCheckPassesOnRulesAndTptSamples(t *testing.T) {
	base := copyProjects(t, "rules", "tpt")
	for _, name := range []string{"rules", "tpt"} {
		if code, out, _ := tpt(t, base, "-C", name, "check"); code != 0 {
			t.Fatalf("%s: exit %d:\n%s", name, code, out)
		}
	}
}

// TestCheckSampleFindings fixes the three mistakes kept in the sample on
// purpose, of the kinds found in flankr at 062c15f: a README title
// differing from its plan's front matter, and two CHANGES.md entries out
// of order.
func TestCheckSampleFindings(t *testing.T) {
	root := filepath.Join(copyProjects(t, "sample"), "sample")
	code, out, _ := tpt(t, root, "check", "--json")
	if code != exitProblem {
		t.Fatalf("exit %d", code)
	}
	golden(t, "check_sample.json", root, out)
}

func TestChangesListMatchesGrep(t *testing.T) {
	path := filepath.Join("..", "..", "CHANGES.md")
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var want []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if line := sc.Text(); strings.HasPrefix(line, "## ") {
			want = append(want, line)
		}
	}
	code, out, _ := tpt(t, filepath.Join("..", ".."), "changes", "list")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	var got []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		parts := strings.SplitN(line, "  ", 3)
		got = append(got, "## "+parts[0]+" — "+parts[2])
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("changes list:\n%s\ngrep:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestGoldenChangesAndCheckJSON(t *testing.T) {
	root := filepath.Join(copyProjects(t, "sample"), "sample")
	code, out, _ := tpt(t, root, "changes", "list", "--json", "--since", "2026-10-27", "--match", "plan 20261027_05")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	golden(t, "changes_list.json", root, out)
	tptRoot := filepath.Join(copyProjects(t, "tpt"), "tpt")
	code, out, _ = tpt(t, tptRoot, "check", "--json")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	golden(t, "check_ok.json", tptRoot, out)
}

// TestCheckClaudeWarningsAndStrict: the Claude configuration is reported as
// warnings, which exit 0, and exit 1 with --strict.
func TestCheckClaudeWarningsAndStrict(t *testing.T) {
	base := copyProjects(t, "rules", "tpt")
	root := filepath.Join(base, "tpt")
	home, _ := installHome(t)
	code, out, _ := tptHome(t, root, home, "check")
	if code != 0 || !strings.Contains(out, "warning CLAUDE_RULES_MISSING") || !strings.Contains(out, "warning CLAUDE_SKILL_MISSING") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	code, out, _ = tptHome(t, root, home, "check", "--strict", "--json")
	if code != exitProblem || !strings.Contains(out, `"ok": false`) || !strings.Contains(out, `"errors": 0`) {
		t.Fatalf("--strict: exit %d:\n%s", code, out)
	}
	// check-agents too, against the sample's own rules text.
	rules := filepath.Join(base, "rules")
	code, out, _ = tptHome(t, rules, home, "check-agents", "--source", "rules/CRITICAL_RULES.md", "--strict")
	if code != exitProblem || !strings.Contains(out, "0 errors, 2 warnings") {
		t.Fatalf("check-agents --strict: exit %d:\n%s", code, out)
	}
}

// TestCheckAgentsWarnsOnFallback: without ~/src/rules, check-agents reads
// the ~/.claude copy and says so.
func TestCheckAgentsWarnsOnFallback(t *testing.T) {
	root, rules, _ := rulesFixture(t)
	home := t.TempDir()
	p := filepath.Join(home, ".claude", "rules", "CRITICAL_RULES.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(rules), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := tptHome(t, root, home, "check-agents")
	if code != 0 || !strings.Contains(out, "warning CLAUDE_RULES_FALLBACK") || !strings.Contains(out, "0 errors, 1 warnings") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
}
