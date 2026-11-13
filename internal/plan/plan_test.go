package plan

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

const sample = "---\n" +
	"title: A sample\n" +
	"date: 2026-10-27\n" +
	"status: Retired (by [Its replacement](docs/design/20261028_01_NEXT_PLAN.md))\n" +
	"living_sections:\n  - L1\n" +
	"owner: tmeade\n" +
	"---\n" +
	"\n" +
	"# A sample\n" +
	"\n" +
	"## 1. Goal\n" +
	"\n" +
	"```markdown\n" +
	"## Amendment — 2026-10-27 09:00 EDT: inside a fence, not counted\n" +
	"```\n" +
	"\n" +
	"     ```` ``` ```` is inline code, not a fence\n" +
	"\n" +
	"## 2. Decisions\n" +
	"\n" +
	"## Amendment — 2026-10-27 12:33 EDT: first (living section L3)\n" +
	"\n" +
	"Body one.\n" +
	"\n" +
	"## Amendment - 2026-10-27 12:34 EDT: a hyphen, not an em dash\n" +
	"## Amendment — 2026-10-27 12:35 -0400: second\n" +
	"\n" +
	"Body two.\n"

func TestParse(t *testing.T) {
	p := Parse("/r", "docs/design/20261027_01_SAMPLE_PLAN.md", []byte(sample), time.UTC)
	if p.Err != nil {
		t.Fatal(p.Err)
	}
	if p.Kind != "plan" || p.NN != 1 || p.FileName.Date != "2026-10-27" {
		t.Fatalf("name %+v", p.FileName)
	}
	if p.StatusBase != "Retired" || !p.StatusValid || p.StatusBy == nil || p.StatusBy.File != "docs/design/20261028_01_NEXT_PLAN.md" {
		t.Fatalf("status %q %+v", p.StatusBase, p.StatusBy)
	}
	if len(p.Headings) != 2 || p.Headings[1].Text != "2. Decisions" {
		t.Fatalf("headings %+v", p.Headings)
	}
	if len(p.Amendments) != 2 {
		t.Fatalf("amendments %+v", p.Amendments)
	}
	a1, a2 := p.Amendments[0], p.Amendments[1]
	if a1.LivingSection != "L3" || a1.Line != 22 || a1.Body != "Body one.\n\n## Amendment - 2026-10-27 12:34 EDT: a hyphen, not an em dash" {
		t.Fatalf("a1 %+v", a1)
	}
	if a2.Timestamp.RFC3339() != "2026-10-27T12:35:00-04:00" || a2.Body != "Body two." {
		t.Fatalf("a2 %+v", a2)
	}
	if len(p.BadAmendments) != 1 || p.BadAmendments[0].Line != 26 {
		t.Fatalf("bad %+v", p.BadAmendments)
	}
	if got := p.Living(); len(got) != 2 || got[0] != "L1" || got[1] != "L3" {
		t.Fatalf("living %v", got)
	}
	if p.Extra["owner"] != "tmeade" {
		t.Fatalf("extra %v", p.Extra)
	}
}

func TestParseFileName(t *testing.T) {
	for name, ok := range map[string]bool{
		"20261027_01_TPT_PLAN.md": true, "20261027_01_FONT_SPEC.md": true,
		"20261027_1_TPT_PLAN.md": false, "20261327_01_X.md": false,
		"20261027_01_tpt_plan.md": false, "20261027_01_X__Y.md": false, "README.md": false,
	} {
		if _, got := ParseFileName(name); got != ok {
			t.Errorf("%s: %v", name, got)
		}
	}
	if f, _ := ParseFileName("20261027_01_FONT_SPEC.md"); f.Kind != "spec" {
		t.Errorf("kind %s", f.Kind)
	}
}

func TestSplitStatus(t *testing.T) {
	for in, want := range map[string][3]any{
		"Draft":                       {"Draft", "", true},
		"In implementation":           {"In implementation", "", true},
		"Superseded (by X_PLAN)":      {"Superseded", "X_PLAN", true},
		"Superseded":                  {"Superseded", "", false},
		"Retired (by)":                {"Retired", "", false},
		"In progress":                 {"In progress", "", false},
		"Retired (by [t](../a/b.md))": {"Retired", "[t](../a/b.md)", true},
		"Consolidated (by Y_PLAN)":    {"Consolidated", "Y_PLAN", true},
		"Consolidated":                {"Consolidated", "", false},
	} {
		b, r, v := SplitStatus(in)
		if b != want[0] || r != want[1] || v != want[2] {
			t.Errorf("%q: %q %q %v", in, b, r, v)
		}
	}
}

func TestResolveRef(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "rules")
	for _, p := range []string{"rules/docs/design/20261027_01_A_PLAN.md", "tpt/docs/design/20261027_01_TPT_PLAN.md"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(base, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(base, p), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for ref, want := range map[string]StatusBy{
		"20261027_01_A_PLAN":                         {File: "docs/design/20261027_01_A_PLAN.md", Exists: true},
		"20261027_01_A_PLAN.md":                      {File: "docs/design/20261027_01_A_PLAN.md", Exists: true},
		"docs/design/20261027_01_A_PLAN.md":          {File: "docs/design/20261027_01_A_PLAN.md", Exists: true},
		"[A](docs/design/20261027_01_A_PLAN.md)":     {File: "docs/design/20261027_01_A_PLAN.md", Exists: true},
		"../tpt/docs/design/20261027_01_TPT_PLAN.md": {File: "../tpt/docs/design/20261027_01_TPT_PLAN.md", External: true, Exists: true},
		"20261027_09_GONE_PLAN":                      {File: "docs/design/20261027_09_GONE_PLAN.md"},
	} {
		got := ResolveRef(root, ref)
		want.Ref = ref
		if got != want {
			t.Errorf("%s: %+v, want %+v", ref, got, want)
		}
	}
}
