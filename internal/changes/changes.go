// Package changes reads the entries of a project's CHANGES.md (Rule 0). It
// never writes.
package changes

import (
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/tmzt/tpt/internal/clock"
	"github.com/tmzt/tpt/internal/plan"
)

// Entry is one "## <timestamp> — <subject>" entry.
type Entry struct {
	Line      int
	Timestamp clock.Timestamp
	Subject   string
	Plans     []string // docs/design/*.md targets linked from its body
}

// Log is CHANGES.md as read.
type Log struct {
	Entries []Entry
	Bad     []plan.BadLine // level-2 headings not of the entry form
}

var (
	entryRE = regexp.MustCompile(`^## (\d{4}-\d{2}-\d{2} \d{2}:\d{2} (?:[A-Z][A-Za-z0-9+-]{1,5}|[+-]\d{2}(?:\d{2})?)) — (.+)$`)
	linkRE  = regexp.MustCompile(`\]\(([^()\s]*docs/design/[^()\s]+\.md)\)`)
)

// Parse reads CHANGES.md's text, outside fenced code blocks.
func Parse(text string, local *time.Location) *Log {
	l := &Log{}
	var fence plan.Fence
	var cur *Entry
	flush := func() {
		if cur != nil {
			l.Entries = append(l.Entries, *cur)
		}
		cur = nil
	}
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		n := i + 1
		if fence.Line(line) {
			continue
		}
		if !strings.HasPrefix(line, "## ") {
			if cur != nil {
				for _, m := range linkRE.FindAllStringSubmatch(line, -1) {
					p := path.Clean(m[1])
					if !contains(cur.Plans, p) {
						cur.Plans = append(cur.Plans, p)
					}
				}
			}
			continue
		}
		m := entryRE.FindStringSubmatch(line)
		var ts clock.Timestamp
		var err error
		if m != nil {
			ts, err = clock.ParseTimestamp(m[1], local)
		}
		if m == nil || err != nil {
			l.Bad = append(l.Bad, plan.BadLine{Line: n, Text: line})
			continue
		}
		flush()
		cur = &Entry{Line: n, Timestamp: ts, Subject: m[2], Plans: []string{}}
	}
	flush()
	return l
}

func contains(s []string, x string) bool {
	for _, y := range s {
		if y == x {
			return true
		}
	}
	return false
}
