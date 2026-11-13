package check

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

const (
	planA = `---
title: Plan A
date: 2026-10-27
status: Superseded (by 20261027_02_B_PLAN)
covers: []
sources: []
related: []
---

# Plan A

## 1. Goal

## Amendment — 2026-10-27 10:00 EDT: one

## Amendment — 2026-10-27 11:00 EDT: status: Superseded (by 20261027_02_B_PLAN)
`
	planB = `---
title: Plan B
date: 2026-10-27
status: Draft
covers: []
sources: []
related: []
---

# Plan B
`
	rowA      = "| [Plan A](docs/design/20261027_01_A_PLAN.md) | 2026-10-27 | Superseded (by [Plan B](docs/design/20261027_02_B_PLAN.md)) | A. |\n"
	rowB      = "| [Plan B](docs/design/20261027_02_B_PLAN.md) | 2026-10-27 | Draft | B. |\n"
	readmeMD  = "# x\n\n## Architectural decisions\n\n| Document | Date | Status | Decision |\n| --- | --- | --- | --- |\n" + rowA + rowB
	changesMD = "## 2026-10-27 09:00 EDT — first\n\nPlan: [Plan A](docs/design/20261027_01_A_PLAN.md)\n\n## 2026-10-27 09:30 EDT — second\n"
)

const (
	fileA = "docs/design/20261027_01_A_PLAN.md"
	fileB = "docs/design/20261027_02_B_PLAN.md"
)

func newYork(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no zone database:", err)
	}
	return loc
}

// project writes the valid fixture, applies edit, and returns the codes
// tpt check reports.
func project(t *testing.T, edit func(files map[string]string)) []string {
	t.Helper()
	files := map[string]string{fileA: planA, fileB: planB, "README.md": readmeMD, "CHANGES.md": changesMD}
	if edit != nil {
		edit(files)
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "docs", "design"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		if text == "" {
			continue // removed by the edit
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r, err := Project(root, newYork(t))
	if err != nil {
		t.Fatal(err)
	}
	var codes []string
	for _, p := range r.Problems {
		codes = append(codes, p.Code)
	}
	sort.Strings(codes)
	return codes
}

func replace(t *testing.T, files map[string]string, name, old, new string) {
	t.Helper()
	if !strings.Contains(files[name], old) {
		t.Fatalf("%s has no %q", name, old)
	}
	files[name] = strings.Replace(files[name], old, new, 1)
}

func TestValidFixtureHasNoProblems(t *testing.T) {
	if codes := project(t, nil); len(codes) != 0 {
		t.Fatalf("problems: %v", codes)
	}
}

func TestEachCodeFromItsOwnFixture(t *testing.T) {
	cases := []struct {
		want string // the codes expected, sorted, comma-separated
		edit func(t *testing.T, f map[string]string)
	}{
		{"BAD_FILENAME", func(t *testing.T, f map[string]string) { f["docs/design/notes.md"] = "notes" }},
		{"FM_MISSING", func(t *testing.T, f map[string]string) { replace(t, f, fileB, "---\ntitle", "title") }},
		{"FM_PARSE", func(t *testing.T, f map[string]string) { replace(t, f, fileB, "covers: []", "covers: [a, b]") }},
		{"FM_MISSING_KEY,README_STATUS", func(t *testing.T, f map[string]string) { replace(t, f, fileB, "status: Draft\n", "") }},
		{"FM_MISSING_LIST", func(t *testing.T, f map[string]string) { replace(t, f, fileB, "covers: []\n", "") }},
		{"FM_DATE_MISMATCH", func(t *testing.T, f map[string]string) {
			replace(t, f, fileB, "date: 2026-10-27", "date: 2026-10-26")
			replace(t, f, "README.md", "B_PLAN.md) | 2026-10-27 | Draft", "B_PLAN.md) | 2026-10-26 | Draft")
		}},
		{"BAD_STATUS", func(t *testing.T, f map[string]string) {
			replace(t, f, fileB, "status: Draft", "status: In progress")
			replace(t, f, "README.md", "| Draft | B. |", "| In progress | B. |")
		}},
		{"BAD_STATUS_REF", func(t *testing.T, f map[string]string) {
			replace(t, f, fileA, "status: Superseded (by 20261027_02_B_PLAN)", "status: Superseded (by 20261027_09_GONE_PLAN)")
			replace(t, f, "README.md", "(by [Plan B](docs/design/20261027_02_B_PLAN.md))", "(by [Gone](docs/design/20261027_09_GONE_PLAN.md))")
		}},
		{"BAD_AMENDMENT_HEADING", func(t *testing.T, f map[string]string) {
			f[fileA] += "\n## Amendment - 2026-10-27 12:00 EDT: a hyphen\n"
		}},
		{"CONSOLIDATED_NOT_LISTED", func(t *testing.T, f map[string]string) {
			replace(t, f, fileA, "status: Superseded (by", "status: Consolidated (by")
			replace(t, f, "README.md", "| Superseded (by [Plan B]", "| Consolidated (by [Plan B]")
		}},
		{"LIST_REF", func(t *testing.T, f map[string]string) {
			replace(t, f, fileB, "related: []\n", "related: []\nsupersedes: 20261027_09_GONE_PLAN.md (prose after it)\n")
		}},
		{"LIST_STATUS", func(t *testing.T, f map[string]string) {
			f["docs/design/20261027_03_C_PLAN.md"] = strings.Replace(planB, "Plan B", "Plan C", -1)
			f["README.md"] += "| [Plan C](docs/design/20261027_03_C_PLAN.md) | 2026-10-27 | Draft | C. |\n"
			replace(t, f, fileB, "related: []\n", "related: []\nsupersedes:\n  - 20261027_03_C_PLAN.md\n")
		}},
		{"STATUS_CYCLE", func(t *testing.T, f map[string]string) {
			replace(t, f, fileB, "status: Draft", "status: Superseded (by 20261027_01_A_PLAN)")
			replace(t, f, "README.md", "| Draft | B. |", "| Superseded (by [Plan A](docs/design/20261027_01_A_PLAN.md)) | B. |")
		}},
		{"AMENDMENT_ORDER", func(t *testing.T, f map[string]string) { replace(t, f, fileA, "10:00 EDT: one", "11:30 EDT: one") }},
		{"AMENDMENT_BEFORE_DATE", func(t *testing.T, f map[string]string) {
			replace(t, f, fileA, "2026-10-27 10:00 EDT: one", "2026-10-26 10:00 EDT: one")
		}},
		{"UNKNOWN_ZONE", func(t *testing.T, f map[string]string) { replace(t, f, fileA, "10:00 EDT: one", "10:00 XYZT: one") }},
		{"README_MISSING", func(t *testing.T, f map[string]string) { f["README.md"] = "" }},
		{"README_MISSING", func(t *testing.T, f map[string]string) {
			replace(t, f, "README.md", "## Architectural decisions", "## Decisions")
		}},
		{"README_NOT_LAST", func(t *testing.T, f map[string]string) { f["README.md"] += "\nmore text\n" }},
		{"README_MISSING_ROW", func(t *testing.T, f map[string]string) { replace(t, f, "README.md", rowB, "") }},
		{"README_EXTRA_ROW", func(t *testing.T, f map[string]string) {
			f["README.md"] += "| [Gone](docs/design/20261027_09_GONE_PLAN.md) | 2026-10-27 | Draft | x |\n"
		}},
		{"README_ORDER", func(t *testing.T, f map[string]string) { replace(t, f, "README.md", rowA+rowB, rowB+rowA) }},
		{"README_TITLE", func(t *testing.T, f map[string]string) { replace(t, f, "README.md", "[Plan A]", "[Plan A!]") }},
		{"README_DATE", func(t *testing.T, f map[string]string) {
			replace(t, f, "README.md", "B_PLAN.md) | 2026-10-27 | Draft", "B_PLAN.md) | 2026-10-26 | Draft")
		}},
		{"README_STATUS", func(t *testing.T, f map[string]string) { replace(t, f, "README.md", "| Draft | B. |", "| Hold | B. |") }},
		{"README_STATUS", func(t *testing.T, f map[string]string) {
			replace(t, f, "README.md", "(by [Plan B](docs/design/20261027_02_B_PLAN.md))", "(by [Plan A](docs/design/20261027_01_A_PLAN.md))")
		}},
		{"README_LINK,README_MISSING_ROW", func(t *testing.T, f map[string]string) {
			replace(t, f, "README.md", "[Plan A](docs/design/", "[Plan A](https://github.com/tmzt/tpt/blob/main/docs/design/")
		}},
		{"CHANGES_BAD_HEADING", func(t *testing.T, f map[string]string) { f["CHANGES.md"] += "\n## not an entry\n" }},
		{"CHANGES_ORDER", func(t *testing.T, f map[string]string) { replace(t, f, "CHANGES.md", "09:30 EDT", "08:30 EDT") }},
	}
	for _, c := range cases {
		got := strings.Join(project(t, func(f map[string]string) { c.edit(t, f) }), ",")
		if got != c.want {
			t.Errorf("want %s, got %s", c.want, got)
		}
	}
}

func TestConsolidatedStatus(t *testing.T) {
	consolidated := func(f map[string]string) {
		replace(t, f, fileA, "status: Superseded (by", "status: Consolidated (by")
		replace(t, f, "README.md", "| Superseded (by [Plan B]", "| Consolidated (by [Plan B]")
		replace(t, f, fileB, "related: []\n", "related: []\nconsolidates:\n  - 20261027_01_A_PLAN.md (steps 2 and 3)\n")
	}
	if codes := project(t, consolidated); len(codes) != 0 {
		t.Fatalf("problems: %v", codes)
	}
	codes := project(t, func(f map[string]string) {
		consolidated(f)
		replace(t, f, fileA, "(by 20261027_02_B_PLAN)", "(by 20261027_09_GONE_PLAN)")
	})
	if strings.Join(codes, ",") != "BAD_STATUS_REF,LIST_STATUS,README_STATUS" {
		t.Fatalf("codes: %v", codes)
	}
}

func TestStatusComparedByResolvedFile(t *testing.T) {
	// The README links the replacement; the front matter names it by its
	// file name rather than its base name. Both resolve to one file.
	codes := project(t, func(f map[string]string) {
		replace(t, f, fileA, "status: Superseded (by 20261027_02_B_PLAN)", "status: Superseded (by 20261027_02_B_PLAN.md)")
	})
	if len(codes) != 0 {
		t.Fatalf("problems: %v", codes)
	}
}
