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

// TestCheckFlankrFindings fixes the three findings in flankr at 062c15f,
// each confirmed by hand as real: a README title differing from its plan's
// front matter, and two CHANGES.md entries out of order.
func TestCheckFlankrFindings(t *testing.T) {
	root := filepath.Join(copyProjects(t, "flankr"), "flankr")
	code, out, _ := tpt(t, root, "check", "--json")
	if code != exitProblem {
		t.Fatalf("exit %d", code)
	}
	golden(t, "check_flankr.json", root, out)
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
	root := filepath.Join(copyProjects(t, "flankr"), "flankr")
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
