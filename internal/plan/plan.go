// Package plan reads the plans and specs in a project's docs/design/: their
// names, front matter, status, body headings and amendments (plan
// 20261027_02, decisions 5 and 6). It never writes.
package plan

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tmzt/tpt/internal/clock"
	"github.com/tmzt/tpt/internal/frontmatter"
)

// DesignDir is where plans live, relative to the root.
const DesignDir = "docs/design"

var nameRE = regexp.MustCompile(`^(\d{8})_(\d{2})_([A-Z0-9]+(?:_[A-Z0-9]+)*)\.md$`)

// FileName is a plan's file name split into its parts.
type FileName struct {
	Base string // the name without .md
	Date string // YYYY-MM-DD
	NN   int
	Name string // the part after NN_
	Kind string // "plan" or "spec"
}

// ParseFileName splits YYYYMMDD_NN_NAME.md; ok is false for any other name.
func ParseFileName(file string) (FileName, bool) {
	m := nameRE.FindStringSubmatch(file)
	if m == nil {
		return FileName{}, false
	}
	d := m[1]
	if _, err := time.Parse("20060102", d); err != nil {
		return FileName{}, false
	}
	nn, _ := strconv.Atoi(m[2])
	kind := "spec"
	if strings.HasSuffix(m[3], "_PLAN") || m[3] == "PLAN" {
		kind = "plan"
	}
	return FileName{
		Base: strings.TrimSuffix(file, ".md"),
		Date: d[:4] + "-" + d[4:6] + "-" + d[6:],
		NN:   nn,
		Name: m[3],
		Kind: kind,
	}, true
}

// Heading is a level-2 heading of the body.
type Heading struct {
	Line int
	Text string
}

// Amendment is one "## Amendment — <timestamp>: <subject>" section.
type Amendment struct {
	Index         int // 1-based
	Line          int
	Timestamp     clock.Timestamp
	Subject       string
	LivingSection string // "" when the subject names none
	Body          string
}

// BadLine is a line that looks like an amendment heading but does not match.
type BadLine struct {
	Line int
	Text string
}

// ParseError is why a file's front matter could not be read.
type ParseError struct {
	Code string // FM_MISSING or FM_PARSE
	Line int
	Msg  string
}

func (e *ParseError) Error() string { return fmt.Sprintf("line %d: %s", e.Line, e.Msg) }

// Plan is one plan or spec.
type Plan struct {
	FileName
	File string // relative to the root, with forward slashes

	Title, Date, Status string
	StatusBase          string
	StatusValid         bool
	StatusRef           string    // the <ref> of "(by <ref>)", or ""
	StatusBy            *StatusBy // resolved StatusRef, or nil
	Covers              []string
	Sources             []string
	Related             []string
	LivingSections      []string
	Extra               map[string]any
	FM                  *frontmatter.Doc

	Headings      []Heading
	Body          string // between the front matter and the first amendment
	Amendments    []Amendment
	BadAmendments []BadLine
	Text          string // the whole file

	Err *ParseError
}

// LastAmendment is the timestamp of the last amendment, or "".
func (p *Plan) LastAmendment() string {
	if len(p.Amendments) == 0 {
		return ""
	}
	return p.Amendments[len(p.Amendments)-1].Timestamp.Text
}

var (
	amendRE  = regexp.MustCompile(`^## Amendment — (\d{4}-\d{2}-\d{2} \d{2}:\d{2} (?:[A-Z][A-Za-z0-9+-]{1,5}|[+-]\d{2}(?:\d{2})?)): (.+)$`)
	livingRE = regexp.MustCompile(`\(living section ([^()]+)\)$`)
	byRE     = regexp.MustCompile(`^(Superseded|Retired|Consolidated) \(by (.+)\)$`)
)

// simpleStatuses are the statuses that take no reference.
var simpleStatuses = map[string]bool{
	"Draft": true, "Hold": true, "In implementation": true, "Implemented": true,
}

// SplitStatus returns a status's base (the words before " (by") and its
// reference, and whether it is one of Rule 1.3's values.
func SplitStatus(s string) (base, ref string, valid bool) {
	if simpleStatuses[s] {
		return s, "", true
	}
	if m := byRE.FindStringSubmatch(s); m != nil {
		return m[1], strings.TrimSpace(m[2]), true
	}
	if i := strings.Index(s, " (by"); i >= 0 {
		return s[:i], "", false
	}
	return s, "", false
}

// Fence tracks fenced code blocks, opened and closed by ``` or ~~~ after
// any indentation.
type Fence struct {
	marker string
}

// Line reports whether line is inside a fence or is a fence line itself.
func (f *Fence) Line(line string) bool {
	t := strings.TrimLeft(line, " \t")
	if f.marker != "" {
		if strings.HasPrefix(t, f.marker) && strings.Trim(strings.TrimSpace(t), f.marker[:1]) == "" {
			f.marker = ""
		}
		return true
	}
	for _, c := range []string{"`", "~"} {
		if strings.HasPrefix(t, c+c+c) {
			n := len(t) - len(strings.TrimLeft(t, c))
			// A backtick fence's info string may not contain a backtick
			// (CommonMark), so "```` ``` ````" is inline code, not a fence.
			if c == "`" && strings.Contains(t[n:], "`") {
				return false
			}
			f.marker = strings.Repeat(c, n)
			return true
		}
	}
	return false
}

// Parse reads one plan file. rel is its path relative to root. A file whose
// front matter cannot be read is returned with Err set.
func Parse(root, rel string, data []byte, local *time.Location) *Plan {
	name, _ := ParseFileName(filepath.Base(rel))
	p := &Plan{FileName: name, File: filepath.ToSlash(rel), Text: string(data), Extra: map[string]any{}}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if len(lines) == 0 || lines[0] != "---" {
		p.Err = &ParseError{Code: "FM_MISSING", Line: 1, Msg: "no front matter: the first line is not ---"}
		return p
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if lines[i] == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		p.Err = &ParseError{Code: "FM_MISSING", Line: 1, Msg: "front matter is not closed by a --- line"}
		return p
	}
	doc, err := frontmatter.Parse(lines[1:end], 2)
	if err != nil {
		var fe *frontmatter.Error
		if errors.As(err, &fe) {
			p.Err = &ParseError{Code: "FM_PARSE", Line: fe.Line, Msg: fe.Msg}
		} else {
			p.Err = &ParseError{Code: "FM_PARSE", Line: 2, Msg: err.Error()}
		}
		return p
	}
	p.FM = doc
	for _, k := range doc.Keys {
		v := doc.Values[k]
		switch k {
		case "title":
			p.Title = v.Scalar
		case "date":
			p.Date = v.Scalar
		case "status":
			p.Status = v.Scalar
		case "covers":
			p.Covers = v.Strings()
		case "sources":
			p.Sources = v.Strings()
		case "related":
			p.Related = v.Strings()
		case "living_sections":
			p.LivingSections = v.Strings()
		default:
			if v.IsList {
				p.Extra[k] = v.List
			} else {
				p.Extra[k] = v.Scalar
			}
		}
	}
	p.StatusBase, p.StatusRef, p.StatusValid = SplitStatus(p.Status)
	if p.StatusRef != "" {
		by := ResolveRef(root, p.StatusRef)
		p.StatusBy = &by
	}
	p.readBody(lines, end+1, local)
	return p
}

// readBody finds the body's level-2 headings and the amendments, outside
// fenced code blocks. start is the index of the first line after the front
// matter.
func (p *Plan) readBody(lines []string, start int, local *time.Location) {
	var fence Fence
	var cur *Amendment
	var body []string
	flush := func() {
		if cur != nil {
			cur.Body = strings.TrimRight(strings.Join(body, "\n"), "\n ")
			cur.Body = strings.TrimLeft(cur.Body, "\n")
			p.Amendments = append(p.Amendments, *cur)
		}
		cur, body = nil, nil
	}
	for i := start; i < len(lines); i++ {
		line := lines[i]
		n := i + 1
		if fence.Line(line) || !strings.HasPrefix(line, "## ") {
			if cur != nil {
				body = append(body, line)
			}
			continue
		}
		if strings.HasPrefix(line, "## Amendment") {
			m := amendRE.FindStringSubmatch(line)
			ts, err := clock.Timestamp{}, error(nil)
			if m != nil {
				ts, err = clock.ParseTimestamp(m[1], local)
			}
			if m == nil || err != nil {
				p.BadAmendments = append(p.BadAmendments, BadLine{Line: n, Text: line})
				if cur != nil {
					body = append(body, line)
				}
				continue
			}
			flush()
			cur = &Amendment{Index: len(p.Amendments) + 1, Line: n, Timestamp: ts, Subject: m[2]}
			if lm := livingRE.FindStringSubmatch(m[2]); lm != nil {
				cur.LivingSection = strings.TrimSpace(lm[1])
			}
			continue
		}
		// Any other level-2 heading ends an amendment's body.
		flush()
		if len(p.Amendments) == 0 {
			p.Headings = append(p.Headings, Heading{Line: n, Text: strings.TrimSpace(line[3:])})
		}
	}
	flush()
	end := len(lines)
	if len(p.Amendments) > 0 {
		end = p.Amendments[0].Line - 1
	}
	if start < end {
		p.Body = strings.Trim(strings.Join(lines[start:end], "\n"), "\n")
	}
}

// Living is every living section: the front-matter list, then those named
// in amendment subjects, each once.
func (p *Plan) Living() []string {
	seen := map[string]bool{}
	out := []string{}
	add := func(s string) {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, s := range p.LivingSections {
		add(s)
	}
	for _, a := range p.Amendments {
		add(a.LivingSection)
	}
	return out
}

// Set is the plans of one project.
type Set struct {
	Root     string
	Plans    []*Plan  // oldest first: date, then NN
	BadNames []string // .md files in docs/design/ not named as plans, relative to the root
}

// Load reads every plan and spec in root's docs/design/. A missing folder
// is an empty set.
func Load(root string, local *time.Location) (*Set, error) {
	s := &Set{Root: root}
	dir := filepath.Join(root, DesignDir)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		rel := DesignDir + "/" + e.Name()
		if _, ok := ParseFileName(e.Name()); !ok {
			s.BadNames = append(s.BadNames, rel)
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		s.Plans = append(s.Plans, Parse(root, rel, data, local))
	}
	sort.SliceStable(s.Plans, func(i, j int) bool { return Less(s.Plans[i], s.Plans[j]) })
	return s, nil
}

// Less orders plans oldest first: by the file name's date, then NN, then
// name.
func Less(a, b *Plan) bool {
	if a.FileName.Date != b.FileName.Date {
		return a.FileName.Date < b.FileName.Date
	}
	if a.NN != b.NN {
		return a.NN < b.NN
	}
	return a.Name < b.Name
}

// ByFile finds a plan by its path relative to the root.
func (s *Set) ByFile(rel string) *Plan {
	rel = filepath.ToSlash(filepath.Clean(rel))
	for _, p := range s.Plans {
		if p.File == rel {
			return p
		}
	}
	return nil
}
