package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func init() {
	readOnlyCommands = append(readOnlyCommands,
		[]string{"plans", "tree"},
		[]string{"plans", "tree", "--json", "--linked"},
		[]string{"plans", "tree", "20261027_01", "--invert"},
	)
}

// treeSample copies the tree sample beside the tpt sample, whose query plan
// it names as an external parent.
func treeSample(t *testing.T) string {
	t.Helper()
	return filepath.Join(copyProjects(t, "tree", "tpt"), "tree")
}

// TestGoldenTree fixes the text and JSON of tpt plans tree on a sample with
// every relation and mark (plan 20261113_01, step 2).
func TestGoldenTree(t *testing.T) {
	root := treeSample(t)
	for _, c := range []struct {
		golden string
		args   []string
	}{
		{"tree.txt", nil},
		{"tree_ascii.txt", []string{"--charset", "ascii"}},
		{"tree_depth.txt", []string{"--prefix", "depth", "--no-header"}},
		{"tree_depth1.txt", []string{"--prefix", "depth", "--depth", "1"}},
		{"tree.json", []string{"--json"}},
		{"tree_linked.json", []string{"--json", "--linked"}},
		{"tree_invert.txt", []string{"20261101_01", "--invert"}},
	} {
		code, out, stderr := tpt(t, root, append([]string{"plans", "tree"}, c.args...)...)
		if code != 0 {
			t.Fatalf("%s: exit %d: %s", c.golden, code, stderr)
		}
		golden(t, c.golden, root, out)
	}
}

func TestTreeMarks(t *testing.T) {
	_, out, _ := tpt(t, treeSample(t), "plans", "tree", "--no-header")
	for _, want := range []string{
		"├── consolidates 20261101_02_VAULT_PLAN [Consolidated] Vault handles\n",
		"│   └── supersedes 20261101_01_VAULT_DRAFT_PLAN [Superseded] First vault draft\n",
		"├── consolidates-part 20261101_03_SECURE_STORE_PLAN [In implementation] Secure store\n",
		"├── retires 20261101_04_KEY_CACHE_PLAN [Retired] Key cache\n",
		"└── consolidates-part 20261101_09_LOST_PLAN (missing)\n",
		"└── consolidates-part 20261101_03_SECURE_STORE_PLAN [In implementation] Secure store (*)\n",
		"(external: ../tpt/docs/design/20261027_02_TPT_QUERY_PLAN.md)\n└── supersedes 20261101_11_BRIDGE_PLAN",
		"20261101_12_ODD_PLAN [In progress] Odd status (bad status)\n",
		"    └── supersedes 20261101_07_PING_PLAN [Superseded] Ping (cycle)\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	if strings.HasPrefix(out, "#") {
		t.Error("--no-header printed the header")
	}
	_, out, _ = tpt(t, treeSample(t), "plans", "tree", "--linked", "--no-header")
	if strings.Contains(out, "ALONE") || strings.Contains(out, "ODD") {
		t.Errorf("--linked kept a plan with no links:\n%s", out)
	}
}

func TestTreeOnSamples(t *testing.T) {
	base := copyProjects(t, "rules", "tpt")
	_, out, _ := tpt(t, filepath.Join(base, "tpt"), "plans", "tree", "--no-header")
	if !strings.Contains(out, "20261027_02_TPT_QUERY_PLAN [In implementation] tpt queries") ||
		!strings.Contains(out, "\n└── supersedes 20261027_01_TPT_PLAN [Superseded] ") {
		t.Fatalf("tpt sample:\n%s", out)
	}
	_, out, _ = tpt(t, filepath.Join(base, "rules"), "plans", "tree", "--no-header")
	if !strings.HasPrefix(out, "20261027_01_TPT_PLAN [Superseded] ") ||
		!strings.Contains(out, "(external: ../tpt/docs/design/20261027_01_TPT_PLAN.md)\n└── supersedes 20261027_01_PLANS_TOOL_PLAN [Superseded] ") {
		t.Fatalf("rules sample:\n%s", out)
	}
}

func TestTreeInvertWholeSuccession(t *testing.T) {
	_, out, _ := tpt(t, treeSample(t), "plans", "tree", "20261101_01", "--invert", "--no-header")
	want := "20261101_01_VAULT_DRAFT_PLAN [Superseded] First vault draft\n" +
		"└── superseded-by 20261101_02_VAULT_PLAN [Consolidated] Vault handles\n" +
		"    └── consolidated-by 20261101_05_KEY_STORE_PLAN [In implementation] Key store\n"
	if out != want {
		t.Fatalf("got\n%s", out)
	}
}

func TestTreeUsage(t *testing.T) {
	root := treeSample(t)
	for _, args := range [][]string{
		{"plans", "tree", "--invert"},
		{"plans", "tree", "--prefix", "dots"},
		{"plans", "tree", "--charset", "latin1"},
		{"plans", "tree", "a", "b"},
		{"plans", "tree", "NO_SUCH"},
	} {
		if code, _, _ := tpt(t, root, args...); code != exitUsage {
			t.Errorf("%v: exit %d", args, code)
		}
	}
}

func TestShowParentsAndChildren(t *testing.T) {
	_, out, _ := tpt(t, treeSample(t), "plans", "show", "20261101_02")
	if !strings.Contains(out, "parents:\n  - consolidated-by docs/design/20261101_05_KEY_STORE_PLAN.md\n") ||
		!strings.Contains(out, "children:\n  - supersedes docs/design/20261101_01_VAULT_DRAFT_PLAN.md\n") {
		t.Fatalf("show:\n%s", out)
	}
	_, out, _ = tpt(t, treeSample(t), "plans", "show", "20261101_10")
	if strings.Contains(out, "parents:") || strings.Contains(out, "children:") {
		t.Fatalf("a plan with no links:\n%s", out)
	}
}
