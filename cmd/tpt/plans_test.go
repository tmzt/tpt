package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/golden")

// copyProjects copies testdata/<name> for each name into one temporary
// directory, side by side, each with a .git folder of its own, and returns
// that directory.
func copyProjects(t *testing.T, names ...string) string {
	t.Helper()
	base := t.TempDir()
	for _, name := range names {
		src := filepath.Join("..", "..", "testdata", name)
		dst := filepath.Join(base, name)
		err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(src, p)
			out := filepath.Join(dst, rel)
			if d.IsDir() {
				return os.MkdirAll(out, 0o755)
			}
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			return os.WriteFile(out, data, 0o644)
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(dst, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return base
}

// grepFile is what grep sees in one plan file.
type grepFile struct {
	base, status, title string
	amendments          []string // lines starting "## Amendment"
	living              bool
}

func grepDesign(t *testing.T, root string) []grepFile {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root, "docs", "design", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	var out []grepFile
	for _, f := range files {
		g := grepFile{base: strings.TrimSuffix(filepath.Base(f), ".md")}
		fh, err := os.Open(f)
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(fh)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			line := sc.Text()
			switch {
			case strings.HasPrefix(line, "status: ") && g.status == "":
				g.status = strings.TrimPrefix(line, "status: ")
			case strings.HasPrefix(line, "title: ") && g.title == "":
				g.title = strings.TrimPrefix(line, "title: ")
			case strings.HasPrefix(line, "## Amendment"):
				g.amendments = append(g.amendments, line)
				if strings.HasSuffix(line, ")") && strings.Contains(line, "(living section ") {
					g.living = true
				}
			}
		}
		fh.Close()
		out = append(out, g)
	}
	return out
}

type listOut struct {
	Root   string     `json:"root"`
	Today  string     `json:"today"`
	Plans  []planJSON `json:"plans"`
	Schema int        `json:"schema"`
}

func listJSON(t *testing.T, dir string, args ...string) listOut {
	t.Helper()
	code, out, stderr := tpt(t, dir, append([]string{"plans", "list", "--json"}, args...)...)
	if code != 0 {
		t.Fatalf("plans list %v: exit %d: %s", args, code, stderr)
	}
	var l listOut
	if err := json.Unmarshal([]byte(out), &l); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return l
}

func bases(l listOut) []string {
	out := []string{}
	for _, p := range l.Plans {
		out = append(out, p.Base)
	}
	return out
}

// matchGrep checks plans list and times against grep on root: every plan
// parses but those in parseErrs (base → line), and statuses, amendment
// counts and times' headings are grep's.
func matchGrep(t *testing.T, root string, parseErrs map[string]int) {
	t.Helper()
	greps := grepDesign(t, root)
	l := listJSON(t, root)
	if len(l.Plans) != len(greps) {
		t.Fatalf("%d plans, grep sees %d files", len(l.Plans), len(greps))
	}
	byBase := map[string]planJSON{}
	for _, p := range l.Plans {
		if line, ok := parseErrs[p.Base]; ok {
			if p.Error == nil || p.Error.Line != line {
				t.Errorf("%s: error %+v, want one at line %d", p.Base, p.Error, line)
			}
			continue
		}
		if p.Error != nil {
			t.Fatalf("%s: %s", p.File, p.Error.Message)
		}
		byBase[p.Base] = p
	}
	for _, g := range greps {
		p, ok := byBase[g.base]
		if !ok {
			continue
		}
		if p.Status == nil || *p.Status != g.status {
			t.Errorf("%s: status %v, grep %q", g.base, p.Status, g.status)
		}
		if len(p.Amendments) != len(g.amendments) {
			t.Errorf("%s: %d amendments, grep %d", g.base, len(p.Amendments), len(g.amendments))
		}
		// times prints the same headings as grep '^## Amendment'.
		code, out, _ := tpt(t, root, "plans", "times", g.base)
		if code != 0 {
			t.Fatalf("times %s: exit %d", g.base, code)
		}
		lines := strings.Split(strings.TrimSpace(out), "\n")[1:]
		if len(lines) != len(g.amendments) {
			t.Fatalf("%s: times has %d lines, grep %d", g.base, len(lines), len(g.amendments))
		}
		for i, line := range lines {
			parts := strings.SplitN(line, "  ", 3)
			if got := "## Amendment — " + parts[0] + ": " + parts[2]; got != g.amendments[i] {
				t.Errorf("%s: times %q, grep %q", g.base, got, g.amendments[i])
			}
		}
	}
}

// TestLibmorphMatchesGrep runs on real plans: libmorph's that name no
// private project (testdata/README.md). One has a nested list, outside
// the subset.
func TestLibmorphMatchesGrep(t *testing.T) {
	root := filepath.Join(copyProjects(t, "libmorph"), "libmorph")
	matchGrep(t, root, map[string]int{"20261014_05_APP_LIMITS_REQUEST_PLAN": 29})
}

func TestSampleMatchesGrep(t *testing.T) {
	matchGrep(t, filepath.Join(copyProjects(t, "sample"), "sample"), nil)
}

func TestListFiltersMatchGrep(t *testing.T) {
	t.Run("sample", func(t *testing.T) {
		listFiltersMatchGrep(t, filepath.Join(copyProjects(t, "sample"), "sample"), "voice", true, "")
	})
	t.Run("libmorph", func(t *testing.T) {
		listFiltersMatchGrep(t, filepath.Join(copyProjects(t, "libmorph"), "libmorph"), "key_store", false,
			"20261014_05_APP_LIMITS_REQUEST_PLAN")
	})
}

// listFiltersMatchGrep compares plans list's filters with grep on root.
// unparsed is a plan that does not parse, so has no status to filter on.
func listFiltersMatchGrep(t *testing.T, root, match string, living bool, unparsed string) {
	greps := grepDesign(t, root)
	for i := range greps {
		if greps[i].base == unparsed {
			greps[i].status = ""
		}
	}
	want := func(keep func(g grepFile) bool) []string {
		out := []string{}
		for _, g := range greps {
			if keep(g) {
				out = append(out, g.base)
			}
		}
		return out
	}
	date := func(g grepFile) string { return g.base[:4] + "-" + g.base[4:6] + "-" + g.base[6:8] }
	statusBase := func(g grepFile) string { s, _, _ := strings.Cut(g.status, " (by"); return s }
	cases := []struct {
		args []string
		keep func(g grepFile) bool
	}{
		{[]string{"--status", "in implementation"}, func(g grepFile) bool { return g.status == "In implementation" }},
		{[]string{"--status", "Implemented", "--status", "retired"}, func(g grepFile) bool {
			return g.status == "Implemented" || statusBase(g) == "Retired"
		}},
		{[]string{"--kind", "spec"}, func(g grepFile) bool { return !strings.HasSuffix(g.base, "_PLAN") }},
		{[]string{"--kind", "plan"}, func(g grepFile) bool { return strings.HasSuffix(g.base, "_PLAN") }},
		{[]string{"--since", "2026-10-24", "--until", "2026-10-27"}, func(g grepFile) bool {
			return date(g) >= "2026-10-24" && date(g) <= "2026-10-27"
		}},
		{[]string{"--since", "today"}, func(g grepFile) bool { return date(g) >= "2026-10-27" }},
		{[]string{"--since", "-2d"}, func(g grepFile) bool { return date(g) >= "2026-10-25" }},
		{[]string{"--match", match}, func(g grepFile) bool {
			return strings.Contains(strings.ToLower(g.base[12:]), match) || strings.Contains(strings.ToLower(g.title), match)
		}},
		{[]string{"--living"}, func(g grepFile) bool { return g.living }},
	}
	for _, c := range cases {
		got := bases(listJSON(t, root, c.args...))
		if w := want(c.keep); strings.Join(got, ",") != strings.Join(w, ",") {
			t.Errorf("%v:\n got %v\nwant %v", c.args, got, w)
		}
	}
	if living && len(want(func(g grepFile) bool { return g.living })) == 0 {
		t.Error("the sample has no living sections to filter")
	}
}

func TestNamingAPlan(t *testing.T) {
	root := filepath.Join(copyProjects(t, "sample"), "sample")
	const want = "20261027_05_VOICE_SUMMARIES_PLAN"
	// fixedNow is 27 October in New York, so NN alone is that day's plan.
	for _, name := range []string{
		want + ".md",
		"docs/design/" + want + ".md",
		want,
		"20261027_05",
		"05",
		"voice_summaries",
	} {
		code, out, stderr := tpt(t, root, "plans", "show", name, "--json")
		if code != 0 {
			t.Fatalf("%s: exit %d: %s", name, code, stderr)
		}
		if !strings.Contains(out, `"base": "`+want+`"`) {
			t.Fatalf("%s resolved elsewhere", name)
		}
	}
	// A path is taken relative to -C, as in git.
	code, _, stderr := tpt(t, filepath.Dir(root), "-C", "sample/docs", "plans", "show", "design/"+want+".md")
	if code != 0 {
		t.Fatalf("path under -C: exit %d: %s", code, stderr)
	}
	// An ambiguous substring exits 2 with its candidates.
	code, out, _ := tpt(t, root, "plans", "show", "voice", "--json")
	if code != exitUsage || !strings.Contains(out, `"code": "AMBIGUOUS"`) || !strings.Contains(out, "VOICE_NAMES") {
		t.Fatalf("ambiguous: exit %d: %s", code, out)
	}
	// NN with no plan today lists the newest plans with that number.
	code, out, _ = tpt(t, root, "--time-offset", "+14:00", "plans", "show", "07", "--json")
	if code != exitUsage || !strings.Contains(out, `"code": "NO_MATCH"`) || !strings.Contains(out, "_07_") {
		t.Fatalf("NN not today: exit %d: %s", code, out)
	}
}

func TestMalformedFrontMatterExits3(t *testing.T) {
	root := t.TempDir()
	design := filepath.Join(root, "docs", "design")
	if err := os.MkdirAll(design, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	src := "---\ntitle: x\ndate: 2026-10-28\nstatus: |+\n  Draft\n---\n# x\n"
	if err := os.WriteFile(filepath.Join(design, "20261028_01_BAD_PLAN.md"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := tpt(t, root, "plans", "show", "BAD")
	if code != exitParse || !strings.Contains(stderr, "line 4") {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	l := listJSON(t, root)
	if len(l.Plans) != 1 || l.Plans[0].Error == nil || l.Plans[0].Error.Line != 4 {
		t.Fatalf("list: %+v", l.Plans)
	}
}

func TestOutsideWorkTreeExits4(t *testing.T) {
	dir := t.TempDir()
	if code, _, _ := tpt(t, filepath.Dir(dir), "plans", "list"); code != exitEnv {
		t.Skip("temporary directory is inside a git work tree")
	}
	code, out, _ := tpt(t, dir, "plans", "list", "--json")
	if code != exitEnv || !strings.Contains(out, "NO_WORK_TREE") {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestExternalStatusReference(t *testing.T) {
	base := copyProjects(t, "rules", "tpt")
	code, out, stderr := tpt(t, base, "-C", "rules", "plans", "show", "PLANS_TOOL", "--json")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	var show struct {
		Plan planJSON `json:"plan"`
	}
	if err := json.Unmarshal([]byte(out), &show); err != nil {
		t.Fatal(err)
	}
	by := show.Plan.StatusBy
	if by == nil || !by.External || !by.Exists || by.File != "../tpt/docs/design/20261027_01_TPT_PLAN.md" {
		t.Fatalf("status_by = %+v", by)
	}
	// Without tpt beside it, the reference names no file.
	alone := copyProjects(t, "rules")
	_, out, _ = tpt(t, alone, "-C", "rules", "plans", "show", "PLANS_TOOL", "--json")
	if !strings.Contains(out, `"exists": false`) {
		t.Fatalf("alone: %s", out)
	}
}

// golden compares out with testdata/golden/<name>, after replacing root with
// <root>.
func golden(t *testing.T, name, root, out string) {
	t.Helper()
	out = strings.ReplaceAll(out, root, "<root>")
	path := filepath.Join("..", "..", "testdata", "golden", name)
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if string(want) != out {
		t.Fatalf("%s differs from golden (run with -update after checking):\n%s", name, out)
	}
}

func TestGoldenPlansJSON(t *testing.T) {
	root := filepath.Join(copyProjects(t, "tpt"), "tpt")
	for _, c := range []struct {
		name string
		args []string
	}{
		{"plans_list.json", []string{"plans", "list", "--json"}},
		{"plans_show.json", []string{"plans", "show", "20261027_02", "--json"}},
		{"plans_show_body.json", []string{"plans", "show", "20261027_01", "--body", "--json"}},
		{"plans_times.json", []string{"plans", "times", "20261027_02", "--json"}},
	} {
		code, out, stderr := tpt(t, root, c.args...)
		if code != 0 {
			t.Fatalf("%v: exit %d: %s", c.args, code, stderr)
		}
		golden(t, c.name, root, out)
	}
}

// readOnlyCommands are run by TestCommandsChangeNothing; each later step
// adds its commands.
var readOnlyCommands = [][]string{
	{"plans", "list"},
	{"plans", "list", "--json", "--living"},
	{"plans", "show", "VOICE_SUMMARIES", "--body"},
	{"plans", "show", "VOICE_SUMMARIES", "--body", "--json"},
	{"changes", "list"},
	{"check"},
	{"-C", "../libmorph", "plans", "list", "--json"},
	{"-C", "../libmorph", "check"},
	{"plans", "times", "05"},
	{"plans", "times", "05", "--json"},
	{"help", "json"},
}

// treeHash records each file's name, size, mode and SHA-256 (decision 2).
func treeHash(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		sum := ""
		if !d.IsDir() {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			h := sha256.Sum256(data)
			sum = hex.EncodeToString(h[:])
		}
		fmt.Fprintf(&b, "%s %d %v %s\n", rel, info.Size(), info.Mode(), sum)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestCommandsChangeNothing(t *testing.T) {
	base := copyProjects(t, "sample", "libmorph", "rules")
	root := filepath.Join(base, "sample")
	before := treeHash(t, base)
	for _, args := range readOnlyCommands {
		if code, _, stderr := tpt(t, root, args...); code > exitProblem {
			t.Fatalf("%v: exit %d: %s", args, code, stderr)
		}
	}
	if after := treeHash(t, base); after != before {
		t.Fatal("a read-only command changed the project")
	}
}
