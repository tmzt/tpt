package changes

import (
	"reflect"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	text := "## 2026-10-27 12:56 EDT — first\n\n" +
		"Plan: [A](docs/design/20261027_01_A_PLAN.md), [B](./docs/design/20261027_02_B_PLAN.md)\n" +
		"and [A again](docs/design/20261027_01_A_PLAN.md)\n\n" +
		"```\n## not a heading, inside a fence\n```\n\n" +
		"## 2026-10-27 13:00 UTC — second\n" +
		"## Not an entry\n"
	l := Parse(text, time.UTC)
	if len(l.Entries) != 2 || len(l.Bad) != 1 || l.Bad[0].Line != 11 {
		t.Fatalf("%+v", l)
	}
	if want := []string{"docs/design/20261027_01_A_PLAN.md", "docs/design/20261027_02_B_PLAN.md"}; !reflect.DeepEqual(l.Entries[0].Plans, want) {
		t.Fatalf("plans %v", l.Entries[0].Plans)
	}
	if e := l.Entries[1]; e.Line != 10 || e.Subject != "second" || !e.Timestamp.Known {
		t.Fatalf("%+v", e)
	}
}
