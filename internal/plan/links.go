package plan

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Relations, named from the parent's side (plan 20261113_01, decision 2).
const (
	Supersedes       = "supersedes"
	Retires          = "retires"
	Consolidates     = "consolidates"
	ConsolidatesPart = "consolidates-part"
)

// Inverse names a relation from the child's side (decision 5, --invert).
var Inverse = map[string]string{
	Supersedes:       "superseded-by",
	Retires:          "retired-by",
	Consolidates:     "consolidated-by",
	ConsolidatesPart: "consolidated-part-by",
}

// statusRelation is the relation a "(by P)" status gives P over the plan.
var statusRelation = map[string]string{
	"Superseded":   Supersedes,
	"Retired":      Retires,
	"Consolidated": Consolidates,
}

// ListKeys are the front-matter keys in which a plan names the plans it
// replaced or gathered (decision 1).
var ListKeys = []string{"consolidates", "supersedes"}

// Node is one end of a link: a plan of the project, or a file outside it
// or missing that a plan names.
type Node struct {
	File     string // relative to the root; ../ when external
	Plan     *Plan  // nil when missing, or external and unreadable
	External bool
	Missing  bool
}

// Base is the node's base name: its file name without .md.
func (n *Node) Base() string {
	return strings.TrimSuffix(filepath.Base(n.File), ".md")
}

// Link is one parent–child link.
type Link struct {
	Parent, Child string // files
	Relation      string
}

// ListEntry is one entry of a consolidates: or supersedes: list.
type ListEntry struct {
	Plan  *Plan  // the plan whose front matter holds it
	Key   string // consolidates or supersedes
	Line  int    // the key's line
	Entry string // the entry as written
	By    StatusBy
}

// Graph is the links between a project's plans (plan 20261113_01,
// decisions 1–3).
type Graph struct {
	Nodes    map[string]*Node
	Parents  map[string][]Link // by child, parents oldest first
	Children map[string][]Link // by parent, children oldest first
	Entries  []ListEntry
}

// refLikeRE matches a word that names a plan: a .md file, a path, or a
// base name.
var refLikeRE = regexp.MustCompile(`(\.md$|/|^\d{8}_\d{2}_)`)

// EntryRef is the reference in a list entry: the link target when it
// starts with a Markdown link, otherwise its first word, without trailing
// punctuation. An entry whose first word does not name a plan (prose such
// as "libmobile docs/design/…") has none: "".
func EntryRef(entry string) string {
	e := strings.TrimSpace(entry)
	if strings.HasPrefix(e, "[") {
		if i := strings.Index(e, ")"); i > 0 {
			if _, t, ok := SplitLink(e[:i+1]); ok {
				return t
			}
		}
	}
	f := strings.Fields(e)
	if len(f) == 0 {
		return ""
	}
	ref := strings.TrimRight(f[0], ",;:")
	if !refLikeRE.MatchString(ref) {
		return ""
	}
	return ref
}

// Links builds the graph of set. An external file a plan is linked to is
// read for its title and status, and followed no further.
func Links(set *Set, local *time.Location) *Graph {
	g := &Graph{Nodes: map[string]*Node{}, Parents: map[string][]Link{}, Children: map[string][]Link{}}
	for _, p := range set.Plans {
		if p.Err == nil {
			g.Nodes[p.File] = &Node{File: p.File, Plan: p}
		}
	}
	node := func(by StatusBy) *Node {
		if n := g.Nodes[by.File]; n != nil {
			return n
		}
		n := &Node{File: by.File, External: by.External, Missing: !by.Exists}
		if by.Exists {
			if data, err := os.ReadFile(filepath.Join(set.Root, filepath.FromSlash(by.File))); err == nil {
				if q := Parse(set.Root, by.File, data, local); q.Err == nil {
					n.Plan = q
				}
			}
		}
		g.Nodes[by.File] = n
		return n
	}
	seen := map[[2]string]bool{}
	add := func(parent, child, rel string) {
		k := [2]string{parent, child}
		if seen[k] {
			return
		}
		seen[k] = true
		l := Link{Parent: parent, Child: child, Relation: rel}
		g.Parents[child] = append(g.Parents[child], l)
		g.Children[parent] = append(g.Children[parent], l)
	}
	// Statuses first, so that a link found both ways takes its relation
	// from the status.
	for _, p := range set.Plans {
		if p.Err != nil || !p.StatusValid || p.StatusBy == nil {
			continue
		}
		if rel, ok := statusRelation[p.StatusBase]; ok {
			add(node(*p.StatusBy).File, p.File, rel)
		}
	}
	for _, p := range set.Plans {
		if p.Err != nil || p.FM == nil {
			continue
		}
		for _, key := range ListKeys {
			v, ok := p.FM.Values[key]
			if !ok {
				continue
			}
			for _, e := range v.Strings() {
				ref := EntryRef(e)
				if ref == "" {
					continue
				}
				by := ResolveRef(set.Root, ref)
				g.Entries = append(g.Entries, ListEntry{Plan: p, Key: key, Line: v.Line, Entry: e, By: by})
				rel := Supersedes
				if key == "consolidates" {
					rel = ConsolidatesPart
				}
				add(p.File, node(by).File, rel)
			}
		}
	}
	for _, ls := range g.Children {
		sort.SliceStable(ls, func(i, j int) bool { return g.less(ls[i].Child, ls[j].Child) })
	}
	for _, ls := range g.Parents {
		sort.SliceStable(ls, func(i, j int) bool { return g.less(ls[i].Parent, ls[j].Parent) })
	}
	return g
}

// less orders files oldest first: by the date and NN of their names, then
// by path.
func (g *Graph) less(a, b string) bool {
	na, oka := ParseFileName(filepath.Base(a))
	nb, okb := ParseFileName(filepath.Base(b))
	if oka && okb && (na.Date != nb.Date || na.NN != nb.NN) {
		if na.Date != nb.Date {
			return na.Date < nb.Date
		}
		return na.NN < nb.NN
	}
	if oka != okb {
		return oka
	}
	return a < b
}

// Sorted returns files oldest first.
func (g *Graph) Sorted(files []string) []string {
	out := append([]string(nil), files...)
	sort.SliceStable(out, func(i, j int) bool { return g.less(out[i], out[j]) })
	return out
}

// Roots are the nodes with no parent, oldest first.
func (g *Graph) Roots() []string {
	var out []string
	for f := range g.Nodes {
		if len(g.Parents[f]) == 0 {
			out = append(out, f)
		}
	}
	return g.Sorted(out)
}

// Cycles returns each cycle of links once, as its files in link order,
// starting from its oldest file.
func (g *Graph) Cycles() [][]string {
	var out [][]string
	found := map[string]bool{}
	state := map[string]int{} // 1 on the path, 2 done
	var path []string
	var visit func(f string)
	visit = func(f string) {
		state[f] = 1
		path = append(path, f)
		for _, l := range g.Children[f] {
			switch state[l.Child] {
			case 0:
				visit(l.Child)
			case 1:
				i := len(path) - 1
				for path[i] != l.Child {
					i--
				}
				c := append([]string(nil), path[i:]...)
				start := 0
				for j := range c {
					if g.less(c[j], c[start]) {
						start = j
					}
				}
				c = append(c[start:], c[:start]...)
				if k := strings.Join(c, "\n"); !found[k] {
					found[k] = true
					out = append(out, c)
				}
			}
		}
		path = path[:len(path)-1]
		state[f] = 2
	}
	files := make([]string, 0, len(g.Nodes))
	for f := range g.Nodes {
		files = append(files, f)
	}
	for _, f := range g.Sorted(files) {
		if state[f] == 0 {
			visit(f)
		}
	}
	return out
}
