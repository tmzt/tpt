package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tmzt/tpt/internal/clock"
	"github.com/tmzt/tpt/internal/plan"
	"github.com/tmzt/tpt/internal/readme"
)

// multi is a flag that may be repeated.
type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(s string) error { *m = append(*m, s); return nil }

func init() {
	commands["plans list"] = &command{
		summary: "list plans and specs, oldest first, with filters",
		usage:   "tpt plans list [--status S]... [--kind plan|spec] [--since DATE] [--until DATE] [--match TEXT] [--living] [--json]",
		shape:   "list",
		flags: func(fs *flag.FlagSet) {
			fs.Var(&multi{}, "status", "keep this status (case-insensitive, may be repeated)")
			fs.String("kind", "", "keep plans or specs")
			fs.String("since", "", "keep files dated on or after DATE (YYYY-MM-DD, today, -<n>d)")
			fs.String("until", "", "keep files dated on or before DATE")
			fs.String("match", "", "keep names or titles containing TEXT (case-insensitive)")
			fs.Bool("living", false, "keep plans with living sections")
		},
		run: runPlansList,
	}
	commands["plans show"] = &command{
		summary: "show a plan's front matter, headings and amendments",
		usage:   "tpt plans show <name> [--body] [--json]",
		shape:   "show",
		flags: func(fs *flag.FlagSet) {
			fs.Bool("body", false, "add the full text of the body and amendments")
		},
		run: runPlansShow,
	}
	commands["plans times"] = &command{
		summary: "print a plan's date and exact amendment timestamps",
		usage:   "tpt plans times <name> [--json]",
		shape:   "times",
		run:     runPlansTimes,
	}
}

// project is what the reading commands load.
type project struct {
	root   string
	set    *plan.Set
	table  *readme.Table // nil when there is no README.md
	readme string        // its text
	links  *plan.Graph   // the links between plans (plan 20261113_01)
}

func (a *app) load() (*project, error) {
	root, err := a.root()
	if err != nil {
		return nil, err
	}
	set, err := plan.Load(root, a.local)
	if err != nil {
		return nil, envErr(err)
	}
	pr := &project{root: root, set: set, links: plan.Links(set, a.local)}
	data, err := os.ReadFile(filepath.Join(root, "README.md"))
	switch {
	case err == nil:
		pr.readme = string(data)
		pr.table = readme.Parse(pr.readme)
	case !errors.Is(err, os.ErrNotExist):
		return nil, envErr(err)
	}
	return pr, nil
}

func (a *app) find(pr *project, name string) (*plan.Plan, error) {
	today, err := a.today()
	if err != nil {
		return nil, err
	}
	p, err := pr.set.Find(name, today, a.abs)
	var fe *plan.FindError
	if errors.As(err, &fe) {
		code := "NO_MATCH"
		if fe.Ambiguous {
			code = "AMBIGUOUS"
		}
		return nil, &cliError{exit: exitUsage, code: code, msg: fe.Error(), candidates: fe.Candidates}
	}
	return p, err
}

func parseErr(p *plan.Plan) error {
	return &cliError{exit: exitParse, code: "PARSE", msg: fmt.Sprintf("%s: %s", p.File, p.Err)}
}

func oneName(cmd string, args []string) (string, error) {
	if len(args) != 1 {
		return "", usageErr("tpt %s takes one <name>, got %d arguments", cmd, len(args))
	}
	return args[0], nil
}

// JSON shapes (plan 20261027_02, decision 12).

type headingJSON struct {
	Line int    `json:"line"`
	Text string `json:"text"`
}

type amendmentJSON struct {
	Index         int     `json:"index"`
	Line          int     `json:"line"`
	Timestamp     string  `json:"timestamp"`
	Time          *string `json:"time"`
	Subject       string  `json:"subject"`
	LivingSection *string `json:"living_section"`
	Body          *string `json:"body"`
}

type readmeRowJSON struct {
	Row      int    `json:"row"`
	Status   string `json:"status"`
	Decision string `json:"decision"`
}

type planErrorJSON struct {
	Code    string `json:"code"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

// linkJSON is one of a plan's parents or children (plan 20261113_01,
// decision 6): a parent's relation is named from the plan's side
// (superseded-by …), a child's from the plan's side too (supersedes …).
type linkJSON struct {
	File     string `json:"file"`
	Relation string `json:"relation"`
}

// planLinks returns a plan's parents and children.
func planLinks(pr *project, p *plan.Plan) (parents, children []linkJSON) {
	parents, children = []linkJSON{}, []linkJSON{}
	for _, l := range pr.links.Parents[p.File] {
		parents = append(parents, linkJSON{File: l.Parent, Relation: plan.Inverse[l.Relation]})
	}
	for _, l := range pr.links.Children[p.File] {
		children = append(children, linkJSON{File: l.Child, Relation: l.Relation})
	}
	return parents, children
}

type planJSON struct {
	File           string          `json:"file"`
	Base           string          `json:"base"`
	DateFromName   string          `json:"date_from_name"`
	NN             int             `json:"nn"`
	Name           string          `json:"name"`
	Kind           string          `json:"kind"`
	Title          *string         `json:"title"`
	Date           *string         `json:"date"`
	Status         *string         `json:"status"`
	StatusBase     *string         `json:"status_base"`
	StatusBy       *plan.StatusBy  `json:"status_by"`
	Covers         []string        `json:"covers"`
	Sources        []string        `json:"sources"`
	Related        []string        `json:"related"`
	LivingSections []string        `json:"living_sections"`
	Extra          map[string]any  `json:"extra"`
	Headings       *[]headingJSON  `json:"headings,omitempty"`
	Body           **string        `json:"body,omitempty"`
	Amendments     []amendmentJSON `json:"amendments"`
	LastAmendment  *string         `json:"last_amendment"`
	Readme         *readmeRowJSON  `json:"readme"`
	Parents        []linkJSON      `json:"parents"`
	Children       []linkJSON      `json:"children"`
	Error          *planErrorJSON  `json:"error"`
}

func strOrNull(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func list(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// planToJSON builds a plan's JSON. full adds headings and body (show);
// withBody fills the bodies.
func planToJSON(pr *project, p *plan.Plan, full, withBody bool) planJSON {
	j := planJSON{
		File:           p.File,
		Base:           p.Base,
		DateFromName:   p.FileName.Date,
		NN:             p.NN,
		Name:           p.Name,
		Kind:           p.Kind,
		Title:          strOrNull(p.Title),
		Date:           strOrNull(p.Date),
		Status:         strOrNull(p.Status),
		StatusBase:     strOrNull(p.StatusBase),
		StatusBy:       p.StatusBy,
		Covers:         list(p.Covers),
		Sources:        list(p.Sources),
		Related:        list(p.Related),
		LivingSections: p.Living(),
		Extra:          p.Extra,
		Amendments:     []amendmentJSON{},
		LastAmendment:  strOrNull(p.LastAmendment()),
	}
	if j.Extra == nil {
		j.Extra = map[string]any{}
	}
	j.Parents, j.Children = planLinks(pr, p)
	if full {
		hs := []headingJSON{}
		for _, h := range p.Headings {
			hs = append(hs, headingJSON{Line: h.Line, Text: h.Text})
		}
		j.Headings = &hs
		var body *string
		if withBody {
			b := p.Body
			body = &b
		}
		j.Body = &body
	}
	for _, am := range p.Amendments {
		aj := amendmentJSON{
			Index:         am.Index,
			Line:          am.Line,
			Timestamp:     am.Timestamp.Text,
			Time:          strOrNull(am.Timestamp.RFC3339()),
			Subject:       am.Subject,
			LivingSection: strOrNull(am.LivingSection),
		}
		if withBody {
			b := am.Body
			aj.Body = &b
		}
		j.Amendments = append(j.Amendments, aj)
	}
	if pr.table != nil {
		if r := pr.table.ByFile(p.File); r != nil {
			j.Readme = &readmeRowJSON{Row: r.Line, Status: r.Status, Decision: r.Decision}
		}
	}
	if p.Err != nil {
		j.Error = &planErrorJSON{Code: p.Err.Code, Line: p.Err.Line, Message: p.Err.Msg}
	}
	return j
}

func runPlansList(a *app, fs *flag.FlagSet, args []string) error {
	if err := noArgs("plans list", args); err != nil {
		return err
	}
	statuses := *fs.Lookup("status").Value.(*multi)
	kind := fs.Lookup("kind").Value.String()
	match := strings.ToLower(fs.Lookup("match").Value.String())
	living := fs.Lookup("living").Value.String() == "true"
	if kind != "" && kind != "plan" && kind != "spec" {
		return usageErr("--kind is plan or spec, not %q", kind)
	}
	today, err := a.today()
	if err != nil {
		return err
	}
	var since, until string
	if v := fs.Lookup("since").Value.String(); v != "" {
		if since, err = clock.DateArg(v, today); err != nil {
			return usageErr("--since: %v", err)
		}
	}
	if v := fs.Lookup("until").Value.String(); v != "" {
		if until, err = clock.DateArg(v, today); err != nil {
			return usageErr("--until: %v", err)
		}
	}
	pr, err := a.load()
	if err != nil {
		return err
	}
	var kept []*plan.Plan
	for _, p := range pr.set.Plans {
		if len(statuses) > 0 {
			ok := false
			for _, s := range statuses {
				if strings.EqualFold(s, p.StatusBase) {
					ok = true
				}
			}
			if !ok {
				continue
			}
		}
		if kind != "" && p.Kind != kind {
			continue
		}
		if since != "" && p.FileName.Date < since {
			continue
		}
		if until != "" && p.FileName.Date > until {
			continue
		}
		if match != "" && !strings.Contains(strings.ToLower(p.Name), match) && !strings.Contains(strings.ToLower(p.Title), match) {
			continue
		}
		if living && len(p.Living()) == 0 {
			continue
		}
		kept = append(kept, p)
	}
	if a.json {
		plans := []planJSON{}
		for _, p := range kept {
			plans = append(plans, planToJSON(pr, p, false, false))
		}
		a.writeJSON(map[string]any{"schema": schema, "root": pr.root, "today": today, "plans": plans})
		return nil
	}
	for _, p := range kept {
		key := strings.Join(strings.SplitN(p.Base, "_", 3)[:2], "_")
		if p.Err != nil {
			fmt.Fprintf(a.stdout, "%s  ERROR  %s: %s\n", key, p.File, p.Err)
			continue
		}
		line := fmt.Sprintf("%s  %s  %s", key, p.Status, p.Title)
		if last := p.LastAmendment(); last != "" {
			line += fmt.Sprintf("  (last amendment %s)", last)
		}
		fmt.Fprintln(a.stdout, line)
	}
	return nil
}

func runPlansShow(a *app, fs *flag.FlagSet, args []string) error {
	name, err := oneName("plans show", args)
	if err != nil {
		return err
	}
	withBody := fs.Lookup("body").Value.String() == "true"
	pr, err := a.load()
	if err != nil {
		return err
	}
	p, err := a.find(pr, name)
	if err != nil {
		return err
	}
	if p.Err != nil {
		return parseErr(p)
	}
	if a.json {
		a.writeJSON(map[string]any{"schema": schema, "plan": planToJSON(pr, p, true, withBody)})
		return nil
	}
	w := a.stdout
	fmt.Fprintf(w, "file:    %s\n", p.File)
	fmt.Fprintf(w, "title:   %s\n", p.Title)
	fmt.Fprintf(w, "date:    %s\n", p.Date)
	fmt.Fprintf(w, "status:  %s\n", p.Status)
	if p.StatusBy != nil {
		note := ""
		if p.StatusBy.External {
			note = " (external)"
		}
		if !p.StatusBy.Exists {
			note += " (missing)"
		}
		fmt.Fprintf(w, "by:      %s%s\n", p.StatusBy.File, note)
	}
	for _, l := range []struct {
		key   string
		items []string
	}{{"covers", p.Covers}, {"sources", p.Sources}, {"related", p.Related}, {"living sections", p.Living()}} {
		if len(l.items) == 0 {
			continue
		}
		fmt.Fprintf(w, "%s:\n", l.key)
		for _, it := range l.items {
			fmt.Fprintf(w, "  - %s\n", it)
		}
	}
	if pr.table != nil {
		if r := pr.table.ByFile(p.File); r != nil {
			fmt.Fprintf(w, "readme:  row at line %d, %s\n", r.Line, r.Status)
		}
	}
	parents, children := planLinks(pr, p)
	for _, l := range []struct {
		key   string
		links []linkJSON
	}{{"parents", parents}, {"children", children}} {
		if len(l.links) == 0 {
			continue
		}
		fmt.Fprintf(w, "%s:\n", l.key)
		for _, k := range l.links {
			fmt.Fprintf(w, "  - %s %s\n", k.Relation, k.File)
		}
	}
	fmt.Fprintln(w, "headings:")
	for _, h := range p.Headings {
		fmt.Fprintf(w, "  %5d  %s\n", h.Line, h.Text)
	}
	fmt.Fprintln(w, "amendments:")
	for _, am := range p.Amendments {
		fmt.Fprintf(w, "  %5d  %s  %s\n", am.Line, am.Timestamp.Text, am.Subject)
	}
	if withBody {
		fmt.Fprintln(w)
		fmt.Fprint(w, p.Text)
		if !strings.HasSuffix(p.Text, "\n") {
			fmt.Fprintln(w)
		}
	}
	return nil
}

type timeJSON struct {
	Index     int    `json:"index"`
	Line      int    `json:"line"`
	Timestamp string `json:"timestamp"`
	Subject   string `json:"subject"`
}

func runPlansTimes(a *app, _ *flag.FlagSet, args []string) error {
	name, err := oneName("plans times", args)
	if err != nil {
		return err
	}
	pr, err := a.load()
	if err != nil {
		return err
	}
	p, err := a.find(pr, name)
	if err != nil {
		return err
	}
	if p.Err != nil {
		return parseErr(p)
	}
	if a.json {
		times := []timeJSON{}
		for _, am := range p.Amendments {
			times = append(times, timeJSON{Index: am.Index, Line: am.Line, Timestamp: am.Timestamp.Text, Subject: am.Subject})
		}
		a.writeJSON(map[string]any{"schema": schema, "file": p.File, "date": strOrNull(p.Date), "times": times})
		return nil
	}
	fmt.Fprintf(a.stdout, "date: %s\n", p.Date)
	for _, am := range p.Amendments {
		fmt.Fprintf(a.stdout, "%s  %d  %s\n", am.Timestamp.Text, am.Line, am.Subject)
	}
	return nil
}
