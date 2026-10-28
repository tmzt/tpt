package readme

import (
	"reflect"
	"testing"
)

func TestSplitCells(t *testing.T) {
	got := SplitCells(`| [a](docs/design/a.md) | 2026-10-27 | Draft | one \| two |`)
	want := []string{"[a](docs/design/a.md)", "2026-10-27", "Draft", `one \| two`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%q", got)
	}
}

func TestParse(t *testing.T) {
	text := "# x\n\nintro\n\n## Architectural decisions\n\n" +
		"| Document | Date | Status | Decision |\n| --- | --- | --- | --- |\n" +
		"| [A, \\| B](docs/design/20261027_01_A_PLAN.md) | 2026-10-27 | Superseded (by [B](docs/design/20261027_02_B_PLAN.md)) | x \\| y |\n" +
		"| [B](docs/design/20261027_02_B_PLAN.md) | 2026-10-27 | Draft | z |\n" +
		"\nafter\n"
	tb := Parse(text)
	if tb.HeadingLine != 5 || tb.HeaderLine != 7 || !tb.HeaderOK || len(tb.Rows) != 2 {
		t.Fatalf("%+v", tb)
	}
	r := tb.Rows[0]
	if r.Title != "A, | B" || r.Link != "docs/design/20261027_01_A_PLAN.md" || r.Decision != "x | y" || r.Line != 9 {
		t.Fatalf("%+v", r)
	}
	if !reflect.DeepEqual(tb.After, []int{12}) {
		t.Fatalf("after %v", tb.After)
	}
	if tb.ByFile("docs/design/20261027_02_B_PLAN.md") == nil {
		t.Fatal("ByFile")
	}
	if Parse("# no table\n").HeadingLine != 0 {
		t.Fatal("heading found")
	}
}
