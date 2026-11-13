package main

import (
	"flag"
	"fmt"
	"strconv"
	"strings"

	"github.com/tmzt/tpt/internal/plan"
)

func init() {
	commands["plans tree"] = &command{
		summary: "print the plans as a tree: each plan above the plans it superseded, retired or consolidated",
		usage:   "tpt plans tree [<name>] [--invert] [--depth N] [--linked] [--prefix indent|depth] [--charset utf8|ascii] [--no-header] [--json]",
		shape:   "tree",
		flags: func(fs *flag.FlagSet) {
			fs.Bool("invert", false, "with <name>: the plan, then each plan that superseded, retired or consolidated it")
			fs.Int("depth", -1, "stop below depth N; roots are depth 0")
			fs.Bool("linked", false, "leave out plans with neither parent nor child")
			fs.String("prefix", "indent", "indent draws the tree; depth prints each line's depth instead")
			fs.String("charset", "utf8", "utf8 or ascii tree drawing")
			fs.Bool("no-header", false, "leave out the two # lines that explain the output")
		},
		run: runPlansTree,
	}
}

// Header lines (plan 20261113_01, decision 4).
const (
	treeHeader       = "# tpt plans tree: each plan above the plans it superseded, retired or consolidated"
	treeHeaderInvert = "# tpt plans tree --invert: a plan above each plan that superseded, retired or consolidated it"
	treeLegend       = "# line: [<relation>] <plan> [<status>] <title>; (*) shown above, (external) another repository, (missing) no such file"
)

// treeNode is one line of the tree, and its JSON (decision 6).
type treeNode struct {
	File       string      `json:"file"`
	Base       string      `json:"base"`
	Title      *string     `json:"title"`
	Status     *string     `json:"status"`
	StatusBase *string     `json:"status_base"`
	Relation   *string     `json:"relation"`
	External   bool        `json:"external"`
	Missing    bool        `json:"missing"`
	ShownAbove bool        `json:"shown_above"`
	Cycle      bool        `json:"cycle"`
	Children   []*treeNode `json:"children"`

	badStatus bool
}

// treeBuilder walks the graph once, marking subtrees already shown.
type treeBuilder struct {
	g      *plan.Graph
	invert bool
	depth  int             // -1: no limit
	shown  map[string]bool // shown in full, with its children
	path   map[string]bool
}

func (b *treeBuilder) build(file string, relation string, depth int) *treeNode {
	n := b.g.Nodes[file]
	t := &treeNode{File: file, Base: n.Base(), External: n.External, Missing: n.Missing, Children: []*treeNode{}}
	if relation != "" {
		t.Relation = &relation
	}
	if p := n.Plan; p != nil {
		t.Title, t.Status, t.StatusBase = strOrNull(p.Title), strOrNull(p.Status), strOrNull(p.StatusBase)
		t.badStatus = !p.StatusValid
	}
	switch {
	case b.path[file]:
		t.Cycle = true
		return t
	case b.shown[file]:
		t.ShownAbove = true
		return t
	}
	if b.depth >= 0 && depth >= b.depth && len(b.links(file)) > 0 {
		return t // cut off, not shown: a later line shows it in full
	}
	b.shown[file] = true
	b.path[file] = true
	for _, l := range b.links(file) {
		if b.invert {
			t.Children = append(t.Children, b.build(l.Parent, plan.Inverse[l.Relation], depth+1))
		} else {
			t.Children = append(t.Children, b.build(l.Child, l.Relation, depth+1))
		}
	}
	delete(b.path, file)
	return t
}

// links are the links followed from file: its parents with --invert,
// otherwise its children.
func (b *treeBuilder) links(file string) []plan.Link {
	if b.invert {
		return b.g.Parents[file]
	}
	return b.g.Children[file]
}

func runPlansTree(a *app, fs *flag.FlagSet, args []string) error {
	if len(args) > 1 {
		return usageErr("tpt plans tree takes at most one <name>, got %d arguments", len(args))
	}
	invert := fs.Lookup("invert").Value.String() == "true"
	linked := fs.Lookup("linked").Value.String() == "true"
	noHeader := fs.Lookup("no-header").Value.String() == "true"
	depth, _ := strconv.Atoi(fs.Lookup("depth").Value.String())
	prefix := fs.Lookup("prefix").Value.String()
	charset := fs.Lookup("charset").Value.String()
	if prefix != "indent" && prefix != "depth" {
		return usageErr("--prefix is indent or depth, not %q", prefix)
	}
	if charset != "utf8" && charset != "ascii" {
		return usageErr("--charset is utf8 or ascii, not %q", charset)
	}
	if invert && len(args) == 0 {
		return usageErr("--invert needs a <name>: tpt plans tree <name> --invert")
	}
	pr, err := a.load()
	if err != nil {
		return err
	}
	g := plan.Links(pr.set, a.local)
	b := &treeBuilder{g: g, invert: invert, depth: depth, shown: map[string]bool{}, path: map[string]bool{}}
	roots := []*treeNode{}
	if len(args) == 1 {
		p, err := a.find(pr, args[0])
		if err != nil {
			return err
		}
		if p.Err != nil {
			return parseErr(p)
		}
		roots = append(roots, b.build(p.File, "", 0))
	} else {
		add := func(f string) {
			if linked && len(g.Children[f]) == 0 && len(g.Parents[f]) == 0 {
				return
			}
			roots = append(roots, b.build(f, "", 0))
		}
		// Plans no root leads to lie on a cycle: start from the oldest
		// of them not yet reached, until every plan is.
		reachable := map[string]bool{}
		var walk func(f string)
		walk = func(f string) {
			if reachable[f] {
				return
			}
			reachable[f] = true
			for _, l := range g.Children[f] {
				walk(l.Child)
			}
		}
		for _, f := range g.Roots() {
			walk(f)
			add(f)
		}
		var all []string
		for f := range g.Nodes {
			all = append(all, f)
		}
		for _, f := range g.Sorted(all) {
			if !reachable[f] {
				walk(f)
				add(f)
			}
		}
	}
	if a.json {
		a.writeJSON(map[string]any{"schema": schema, "root": pr.root, "roots": roots})
		return nil
	}
	w := a.stdout
	if !noHeader {
		if invert {
			fmt.Fprintln(w, treeHeaderInvert)
		} else {
			fmt.Fprintln(w, treeHeader)
		}
		fmt.Fprintln(w, treeLegend)
	}
	branch, last, pipe := "├── ", "└── ", "│   "
	if charset == "ascii" {
		branch, last, pipe = "|-- ", "`-- ", "|   "
	}
	var print func(t *treeNode, lead string, d int, isLast bool)
	print = func(t *treeNode, lead string, d int, isLast bool) {
		line := treeLine(t)
		var next string
		switch {
		case prefix == "depth":
			line = strconv.Itoa(d) + " " + line
		case d == 0:
		case isLast:
			line, next = lead+last+line, lead+"    "
		default:
			line, next = lead+branch+line, lead+pipe
		}
		fmt.Fprintln(w, line)
		for i, c := range t.Children {
			print(c, next, d+1, i == len(t.Children)-1)
		}
	}
	for _, r := range roots {
		print(r, "", 0, true)
	}
	return nil
}

// treeLine is one node's text: [<relation>] <plan> [<status>] <title>
// and its marks (decision 4).
func treeLine(t *treeNode) string {
	var parts []string
	if t.Relation != nil {
		parts = append(parts, *t.Relation)
	}
	parts = append(parts, t.Base)
	if t.Status != nil {
		s := *t.StatusBase
		if t.badStatus {
			s = *t.Status
		}
		parts = append(parts, "["+s+"]")
	}
	if t.Title != nil {
		parts = append(parts, *t.Title)
	}
	if t.badStatus {
		parts = append(parts, "(bad status)")
	}
	if t.External {
		parts = append(parts, "(external: "+t.File+")")
	}
	if t.Missing {
		parts = append(parts, "(missing)")
	}
	if t.ShownAbove {
		parts = append(parts, "(*)")
	}
	if t.Cycle {
		parts = append(parts, "(cycle)")
	}
	return strings.Join(parts, " ")
}
