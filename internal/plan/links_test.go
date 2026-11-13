package plan

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// planText is a minimal plan with the given status and extra front matter.
func planText(title, status, extra string) string {
	return "---\ntitle: " + title + "\ndate: 2026-11-01\nstatus: " + status + "\n" + extra + "---\n\n# " + title + "\n"
}

// linkProject writes files (base name → text) into a project's
// docs/design/, and the rest (path → text) as they are, and loads it.
func linkProject(t *testing.T, plans map[string]string, other map[string]string) (*Set, *Graph) {
	t.Helper()
	base := t.TempDir()
	root := filepath.Join(base, "p")
	for name, text := range plans {
		other["p/docs/design/"+name+".md"] = text
	}
	for rel, text := range other {
		p := filepath.Join(base, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	set, err := Load(root, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	return set, Links(set, time.UTC)
}

func edges(g *Graph) []string {
	var out []string
	for _, parent := range g.Sorted(keys(g.Children)) {
		for _, l := range g.Children[parent] {
			out = append(out, l.Parent+" "+l.Relation+" "+l.Child)
		}
	}
	return out
}

func keys(m map[string][]Link) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

const d = "docs/design/"

func TestLinksEachRelation(t *testing.T) {
	_, g := linkProject(t, map[string]string{
		"20261101_01_A_PLAN": planText("A", "Superseded (by 20261101_05_E_PLAN)", ""),
		"20261101_02_B_PLAN": planText("B", "Retired (by [E](20261101_05_E_PLAN.md))", ""),
		"20261101_03_C_PLAN": planText("C", "Consolidated (by 20261101_05_E_PLAN)", ""),
		"20261101_04_D_PLAN": planText("D", "In implementation", ""),
		"20261101_05_E_PLAN": planText("E", "Draft",
			"consolidates:\n  - 20261101_03_C_PLAN.md (all of it)\n  - \"docs/design/20261101_04_D_PLAN.md (steps 3 and 4)\"\n"+
				"supersedes: 20261101_01_A_PLAN\n"),
		"20261101_06_F_PLAN": planText("F", "Draft", ""),
	}, map[string]string{})
	want := []string{
		d + "20261101_05_E_PLAN.md supersedes " + d + "20261101_01_A_PLAN.md",
		d + "20261101_05_E_PLAN.md retires " + d + "20261101_02_B_PLAN.md",
		d + "20261101_05_E_PLAN.md consolidates " + d + "20261101_03_C_PLAN.md",
		d + "20261101_05_E_PLAN.md consolidates-part " + d + "20261101_04_D_PLAN.md",
	}
	if got := edges(g); !reflect.DeepEqual(got, want) {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got := g.Roots(); !reflect.DeepEqual(got, []string{d + "20261101_05_E_PLAN.md", d + "20261101_06_F_PLAN.md"}) {
		t.Fatalf("roots %v", got)
	}
	if len(g.Entries) != 3 || len(g.Cycles()) != 0 {
		t.Fatalf("entries %d, cycles %v", len(g.Entries), g.Cycles())
	}
}

func TestLinksTwoParentsExternalMissingCycle(t *testing.T) {
	_, g := linkProject(t, map[string]string{
		"20261101_01_A_PLAN": planText("A", "In implementation", ""),
		"20261101_02_B_PLAN": planText("B", "Draft", "consolidates: 20261101_01_A_PLAN.md\n"),
		"20261101_03_C_PLAN": planText("C", "Draft", "consolidates:\n  - 20261101_01_A_PLAN.md\n  - 20261101_09_GONE_PLAN.md\n  - libmobile docs/design/20261101_01_X_PLAN.md\n"),
		"20261101_04_D_PLAN": planText("D", "Superseded (by ../q/docs/design/20261101_01_Q_PLAN.md)", ""),
		"20261101_05_E_PLAN": planText("E", "Superseded (by 20261101_06_F_PLAN)", ""),
		"20261101_06_F_PLAN": planText("F", "Superseded (by 20261101_05_E_PLAN)", ""),
	}, map[string]string{
		"q/docs/design/20261101_01_Q_PLAN.md": planText("Q", "Implemented", ""),
	})
	a := d + "20261101_01_A_PLAN.md"
	if ps := g.Parents[a]; len(ps) != 2 || ps[0].Parent != d+"20261101_02_B_PLAN.md" || ps[1].Relation != ConsolidatesPart {
		t.Fatalf("A's parents %+v", ps)
	}
	gone := g.Nodes[d+"20261101_09_GONE_PLAN.md"]
	if gone == nil || !gone.Missing || gone.Plan != nil {
		t.Fatalf("missing node %+v", gone)
	}
	q := g.Nodes["../q/docs/design/20261101_01_Q_PLAN.md"]
	if q == nil || !q.External || q.Missing || q.Plan == nil || q.Plan.Title != "Q" || q.Plan.Status != "Implemented" {
		t.Fatalf("external node %+v", q)
	}
	// The prose entry has no reference: no link, no entry.
	if len(g.Entries) != 3 {
		t.Fatalf("entries %+v", g.Entries)
	}
	cycles := g.Cycles()
	if len(cycles) != 1 || !reflect.DeepEqual(cycles[0], []string{d + "20261101_05_E_PLAN.md", d + "20261101_06_F_PLAN.md"}) {
		t.Fatalf("cycles %v", cycles)
	}
	roots := g.Roots()
	if !reflect.DeepEqual(roots, []string{"../q/docs/design/20261101_01_Q_PLAN.md", d + "20261101_02_B_PLAN.md", d + "20261101_03_C_PLAN.md"}) {
		t.Fatalf("roots %v", roots)
	}
}

func TestEntryRef(t *testing.T) {
	for in, want := range map[string]string{
		"docs/design/20261016_04_X_PLAN.md (Draft; its goals carry forward)": "docs/design/20261016_04_X_PLAN.md",
		"20261002_11_libentangle_SPEC.md (on Hold): replaced":                "20261002_11_libentangle_SPEC.md",
		"[The X plan](20261016_04_X_PLAN.md) (in part)":                      "20261016_04_X_PLAN.md",
		"20261016_04_X_PLAN, steps 2 and 3":                                  "20261016_04_X_PLAN",
		"libmobile docs/design/20261022_04_KEY_STORE_PLAN.md":                "",
		"the key store half of libdevice":                                    "",
		"":                                                                   "",
	} {
		if got := EntryRef(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
