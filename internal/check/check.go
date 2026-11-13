// Package check implements tpt check and tpt check-agents: they read a
// project's planning documents and report what does not match the rules,
// and never change a file.
package check

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tmzt/tpt/internal/changes"
	"github.com/tmzt/tpt/internal/clock"
	"github.com/tmzt/tpt/internal/plan"
	"github.com/tmzt/tpt/internal/readme"
)

// Severities.
const (
	Error   = "error"
	Warning = "warning"
)

// Problem is one finding.
type Problem struct {
	Code     string
	Severity string
	File     string // relative to the root
	Line     int    // 0 when it concerns the whole file
	Message  string
}

// Report is everything a check found.
type Report struct {
	Problems []Problem
}

// Counts returns the number of errors and warnings.
func (r *Report) Counts() (errs, warns int) {
	for _, p := range r.Problems {
		if p.Severity == Error {
			errs++
		} else {
			warns++
		}
	}
	return errs, warns
}

func (r *Report) add(code, sev, file string, line int, format string, a ...any) {
	r.Problems = append(r.Problems, Problem{Code: code, Severity: sev, File: file, Line: line, Message: fmt.Sprintf(format, a...)})
}

// Project runs tpt check on the project at root (plan 20261027_02,
// decision 10).
func Project(root string, local *time.Location) (*Report, error) {
	set, err := plan.Load(root, local)
	if err != nil {
		return nil, err
	}
	r := &Report{}
	for _, f := range set.BadNames {
		r.add("BAD_FILENAME", Error, f, 0, "not named YYYYMMDD_NN_NAME.md")
	}
	for _, p := range set.Plans {
		checkPlan(r, p)
	}
	checkLinks(r, set, local)
	if err := checkReadme(r, root, set); err != nil {
		return nil, err
	}
	if err := checkChanges(r, root, local); err != nil {
		return nil, err
	}
	return r, nil
}

func checkPlan(r *Report, p *plan.Plan) {
	if p.Err != nil {
		r.add(p.Err.Code, Error, p.File, p.Err.Line, "%s", p.Err.Msg)
		return
	}
	for _, k := range []string{"title", "date", "status"} {
		if v, ok := p.FM.Values[k]; !ok || v.Scalar == "" {
			r.add("FM_MISSING_KEY", Error, p.File, 1, "front matter has no %s", k)
		}
	}
	for _, k := range []string{"covers", "sources", "related"} {
		if _, ok := p.FM.Values[k]; !ok {
			r.add("FM_MISSING_LIST", Warning, p.File, 1, "front matter has no %s", k)
		}
	}
	if v, ok := p.FM.Values["date"]; ok && p.Date != "" && p.Date != p.FileName.Date {
		r.add("FM_DATE_MISMATCH", Error, p.File, v.Line, "date %s is not the file name's date %s", p.Date, p.FileName.Date)
	}
	statusLine := 1
	if v, ok := p.FM.Values["status"]; ok {
		statusLine = v.Line
	}
	if p.Status != "" && !p.StatusValid {
		r.add("BAD_STATUS", Error, p.File, statusLine, "status %q is not one of Rule 1.3's values", p.Status)
	}
	if p.StatusBy != nil && !p.StatusBy.Exists {
		r.add("BAD_STATUS_REF", Error, p.File, statusLine, "(by %s) names no file (looked for %s)", p.StatusRef, p.StatusBy.File)
	}
	for _, b := range p.BadAmendments {
		r.add("BAD_AMENDMENT_HEADING", Error, p.File, b.Line, "not \"## Amendment — YYYY-MM-DD HH:MM TZ: <subject>\": %q", b.Text)
	}
	for i, a := range p.Amendments {
		if !a.Timestamp.Known {
			r.add("UNKNOWN_ZONE", Warning, p.File, a.Line, "zone of %q is not known; ordered by its text", a.Timestamp.Text)
		}
		if i > 0 && clock.Before(a.Timestamp, p.Amendments[i-1].Timestamp) {
			r.add("AMENDMENT_ORDER", Error, p.File, a.Line, "%s is earlier than the amendment before it (%s)", a.Timestamp.Text, p.Amendments[i-1].Timestamp.Text)
		}
		if p.Date != "" && a.Timestamp.Day < p.Date {
			r.add("AMENDMENT_BEFORE_DATE", Error, p.File, a.Line, "%s is before the plan's date %s", a.Timestamp.Text, p.Date)
		}
	}
}

func checkReadme(r *Report, root string, set *plan.Set) error {
	const file = "README.md"
	data, err := os.ReadFile(filepath.Join(root, file))
	if errors.Is(err, os.ErrNotExist) {
		r.add("README_MISSING", Error, file, 0, "no README.md")
		return nil
	}
	if err != nil {
		return err
	}
	t := readme.Parse(string(data))
	if t.HeadingLine == 0 {
		r.add("README_MISSING", Error, file, 0, "no %q section", readme.Heading)
		return nil
	}
	if !t.HeaderOK {
		line := t.HeaderLine
		if line == 0 {
			line = t.HeadingLine
		}
		r.add("README_MISSING", Error, file, line, "no table with the header | Document | Date | Status | Decision | and a delimiter row")
		return nil
	}
	if len(t.After) > 0 {
		r.add("README_NOT_LAST", Error, file, t.After[0], "text after the decision table; nothing may follow it (Rule 4.1)")
	}
	var prev *plan.Plan
	for _, row := range t.Rows {
		if !row.LinkOK {
			r.add("README_EXTRA_ROW", Error, file, row.Line, "the Document cell is not a link to a plan")
			continue
		}
		if strings.Contains(row.Link, "://") || strings.HasPrefix(row.Link, "/") {
			r.add("README_LINK", Error, file, row.Line, "link %s is absolute or a URL; use a relative link (Rule 4.2)", row.Link)
			continue
		}
		p := set.ByFile(row.File())
		if p == nil {
			r.add("README_EXTRA_ROW", Error, file, row.Line, "%s is not a plan or spec in docs/design/", row.Link)
			continue
		}
		if prev != nil && plan.Less(p, prev) {
			r.add("README_ORDER", Error, file, row.Line, "%s comes after %s; rows are oldest first", p.Base, prev.Base)
		}
		prev = p
		if p.Err != nil {
			continue
		}
		if row.Title != p.Title {
			r.add("README_TITLE", Error, file, row.Line, "title %q is not the front matter's %q", row.Title, p.Title)
		}
		if row.Date != p.Date {
			r.add("README_DATE", Error, file, row.Line, "date %s is not the front matter's %s", row.Date, p.Date)
		}
		if !sameStatus(root, row.Status, p) {
			r.add("README_STATUS", Error, file, row.Line, "status %q is not the front matter's %q", row.Status, p.Status)
		}
	}
	for _, p := range set.Plans {
		if t.ByFile(p.File) == nil {
			r.add("README_MISSING_ROW", Error, file, 0, "no row for %s", p.File)
		}
	}
	return nil
}

// sameStatus compares a README Status cell with a plan's status, a
// "(by <ref>)" by the file each side resolves to.
func sameStatus(root, cell string, p *plan.Plan) bool {
	if cell == p.Status {
		return true
	}
	base, ref, valid := plan.SplitStatus(cell)
	if !valid || !p.StatusValid || base != p.StatusBase || ref == "" || p.StatusBy == nil {
		return false
	}
	return plan.ResolveRef(root, ref).File == p.StatusBy.File
}

func checkChanges(r *Report, root string, local *time.Location) error {
	const file = "CHANGES.md"
	data, err := os.ReadFile(filepath.Join(root, file))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	l := changes.Parse(string(data), local)
	for _, b := range l.Bad {
		r.add("CHANGES_BAD_HEADING", Error, file, b.Line, "not \"## YYYY-MM-DD HH:MM TZ — <subject>\": %q", b.Text)
	}
	for i, e := range l.Entries {
		if !e.Timestamp.Known {
			r.add("UNKNOWN_ZONE", Warning, file, e.Line, "zone of %q is not known; ordered by its text", e.Timestamp.Text)
		}
		if i > 0 && clock.Before(e.Timestamp, l.Entries[i-1].Timestamp) {
			r.add("CHANGES_ORDER", Error, file, e.Line, "%s is earlier than the entry before it (%s)", e.Timestamp.Text, l.Entries[i-1].Timestamp.Text)
		}
	}
	return nil
}
