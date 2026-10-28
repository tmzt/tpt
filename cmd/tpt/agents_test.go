package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func init() {
	readOnlyCommands = append(readOnlyCommands, []string{"check-agents", "--source", "../rules/rules/CRITICAL_RULES.md", "--diff"})
}

type agentsOut struct {
	OK       bool          `json:"ok"`
	Problems []problemJSON `json:"problems"`
	Sections []sectionJSON `json:"sections"`
}

func checkAgents(t *testing.T, dir string, args ...string) (int, agentsOut) {
	t.Helper()
	code, out, stderr := tpt(t, dir, append([]string{"check-agents", "--json"}, args...)...)
	var r agentsOut
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("%v: %s%s", err, out, stderr)
	}
	return code, r
}

func TestCheckAgentsThisRepositoryAgainstCanonical(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	src := filepath.Join(home, "src", "rules", "rules", "CRITICAL_RULES.md")
	if _, err := os.Stat(src); err != nil {
		t.Skip("no ~/src/rules checkout")
	}
	for _, dir := range []string{filepath.Join("..", ".."), filepath.Join(home, "src", "rules")} {
		if code, r := checkAgents(t, dir, "--source", src); code != 0 {
			t.Fatalf("%s: exit %d: %+v", dir, code, r.Problems)
		}
	}
}

// rulesFixture copies the rules sample and returns its root, its rules text
// and its AGENTS.md.
func rulesFixture(t *testing.T) (root, rules, agents string) {
	t.Helper()
	root = filepath.Join(copyProjects(t, "rules"), "rules")
	r, err := os.ReadFile(filepath.Join(root, "rules", "CRITICAL_RULES.md"))
	if err != nil {
		t.Fatal(err)
	}
	a, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	return root, string(r), string(a)
}

func writeAgents(t *testing.T, root, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCheckAgentsSamplePasses(t *testing.T) {
	root, _, _ := rulesFixture(t)
	if code, r := checkAgents(t, root, "--source", "rules/CRITICAL_RULES.md"); code != 0 || !r.OK || r.Sections == nil || len(r.Sections) != 0 {
		t.Fatalf("exit %d: %+v", code, r)
	}
}

func TestCheckAgentsChangedSection(t *testing.T) {
	root, _, agents := rulesFixture(t)
	old := "   proposed to the owner first: what changes,"
	if !strings.Contains(agents, old) {
		old = agents[strings.Index(agents, "## CRITICAL RULE 2"):]
		old = old[strings.Index(old, "\n1. ")+1:]
		old = old[:strings.Index(old, "\n")]
	}
	writeAgents(t, root, strings.Replace(agents, old, old+" (changed)", 1))
	code, r := checkAgents(t, root, "--source", "rules/CRITICAL_RULES.md", "--diff")
	if code != exitProblem {
		t.Fatalf("exit %d", code)
	}
	var differs []sectionJSON
	for _, s := range r.Sections {
		if s.State != "same" {
			differs = append(differs, s)
		}
	}
	if len(differs) != 1 || differs[0].Heading != "## CRITICAL RULE 2: DISCUSS BEFORE CHANGING A PLAN" || differs[0].State != "differs" {
		t.Fatalf("sections %+v", differs)
	}
	d := *differs[0].Diff
	if !strings.Contains(d, "\n-"+old+"\n+"+old+" (changed)\n") || !strings.HasPrefix(d, "--- rules/CRITICAL_RULES.md\n+++ AGENTS.md\n@@ ") {
		t.Fatalf("diff:\n%s", d)
	}
	golden(t, "check_agents_changed.json", root, mustRun(t, root, "check-agents", "--json", "--diff", "--source", "rules/CRITICAL_RULES.md"))
}

func mustRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	_, out, _ := tpt(t, dir, args...)
	return out
}

func TestCheckAgentsMissingSection(t *testing.T) {
	root, _, agents := rulesFixture(t)
	start := strings.Index(agents, "## Voice agents")
	end := strings.Index(agents, "\n---\n\n# This project")
	writeAgents(t, root, agents[:start]+agents[end+1:])
	code, r := checkAgents(t, root, "--source", "rules/CRITICAL_RULES.md")
	if code != exitProblem {
		t.Fatalf("exit %d", code)
	}
	var states []string
	for _, s := range r.Sections {
		if s.State != "same" {
			states = append(states, s.Heading+": "+s.State)
		}
	}
	if strings.Join(states, "; ") != "## Voice agents: missing" {
		t.Fatalf("sections: %v", states)
	}
}

func TestCheckAgentsNeedsProjectSection(t *testing.T) {
	root, rules, _ := rulesFixture(t)
	writeAgents(t, root, rules)
	code, r := checkAgents(t, root, "--source", "rules/CRITICAL_RULES.md")
	if code != exitProblem || len(r.Problems) != 1 || r.Problems[0].Code != "AGENTS_NO_PROJECT_SECTION" {
		t.Fatalf("exit %d: %+v", code, r.Problems)
	}
}

func TestCheckAgentsDefaultSource(t *testing.T) {
	root, rules, _ := rulesFixture(t)
	home := t.TempDir()
	installed := filepath.Join(home, ".claude", "rules", "CRITICAL_RULES.md")
	if err := os.MkdirAll(filepath.Dir(installed), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installed, []byte(strings.Replace(rules, "CRITICAL RULE 0", "RULE ZERO", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	a := &app{env: env{getenv: func(k string) string {
		if k == "HOME" {
			return home
		}
		return ""
	}}, dir: root}
	// Only the installed copy: it is used.
	if got, err := a.rulesSource(""); err != nil || got != installed {
		t.Fatalf("source %s, %v", got, err)
	}
	// The canonical checkout wins when present.
	canonical := filepath.Join(home, "src", "rules", "rules", "CRITICAL_RULES.md")
	if err := os.MkdirAll(filepath.Dir(canonical), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(canonical, []byte(rules), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, _ := a.rulesSource(""); got != canonical {
		t.Fatalf("source %s", got)
	}
}
