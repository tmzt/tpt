// Package readme reads the README's "## Architectural decisions" table
// (Rule 4). It never writes.
package readme

import (
	"path"
	"strings"

	"github.com/tmzt/tpt/internal/plan"
)

// Heading starts the decision table's section.
const Heading = "## Architectural decisions"

// Header is the table's header row, exactly.
var Header = []string{"Document", "Date", "Status", "Decision"}

// Row is one row of the table.
type Row struct {
	Line     int // 1-based line in README.md
	Cells    []string
	Title    string // the Document link's text, \| unescaped
	Link     string // the Document link's target, as written
	LinkOK   bool   // the Document cell is a Markdown link
	Date     string
	Status   string
	Decision string
}

// File is the link target cleaned, relative to the root, with forward
// slashes.
func (r Row) File() string {
	return path.Clean(r.Link)
}

// Table is the decision table as found.
type Table struct {
	HeadingLine int  // 0 when the section is missing
	HeaderLine  int  // 0 when no table follows the heading
	HeaderOK    bool // the header row is exactly Header, with a delimiter row
	Rows        []Row
	After       []int // non-blank lines after the table
}

// Parse reads the table from a README's text.
func Parse(text string) *Table {
	t := &Table{}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	i := 0
	for ; i < len(lines); i++ {
		if strings.TrimRight(lines[i], " \t") == Heading {
			t.HeadingLine = i + 1
			break
		}
	}
	if t.HeadingLine == 0 {
		return t
	}
	i++
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i < len(lines) && isRow(lines[i]) {
		t.HeaderLine = i + 1
		header := SplitCells(lines[i])
		i++
		delim := i < len(lines) && isDelimiter(lines[i])
		if delim {
			i++
		}
		t.HeaderOK = delim && equal(header, Header)
		for ; i < len(lines) && isRow(lines[i]); i++ {
			t.Rows = append(t.Rows, parseRow(lines[i], i+1))
		}
	}
	for ; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) != "" {
			t.After = append(t.After, i+1)
		}
	}
	return t
}

// ByFile returns the row whose Document link names file (relative to the
// root), or nil.
func (t *Table) ByFile(file string) *Row {
	for i := range t.Rows {
		if t.Rows[i].LinkOK && t.Rows[i].File() == file {
			return &t.Rows[i]
		}
	}
	return nil
}

func isRow(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "|")
}

func isDelimiter(line string) bool {
	cells := SplitCells(line)
	if len(cells) == 0 {
		return false
	}
	for _, c := range cells {
		if strings.Trim(c, ":-") != "" || !strings.Contains(c, "-") {
			return false
		}
	}
	return true
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// SplitCells splits a table row on | not preceded by \, dropping the empty
// cells outside its first and last |, and trims each cell.
func SplitCells(line string) []string {
	line = strings.TrimSpace(line)
	var cells []string
	var b strings.Builder
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '\\' && i+1 < len(line) && line[i+1] == '|' {
			b.WriteString(`\|`)
			i++
			continue
		}
		if c == '|' {
			cells = append(cells, strings.TrimSpace(b.String()))
			b.Reset()
			continue
		}
		b.WriteByte(c)
	}
	cells = append(cells, strings.TrimSpace(b.String()))
	if len(cells) > 0 && cells[0] == "" && strings.HasPrefix(line, "|") {
		cells = cells[1:]
	}
	if len(cells) > 0 && cells[len(cells)-1] == "" && strings.HasSuffix(line, "|") {
		cells = cells[:len(cells)-1]
	}
	return cells
}

// Unescape turns \| back into |.
func Unescape(s string) string {
	return strings.ReplaceAll(s, `\|`, "|")
}

func parseRow(line string, n int) Row {
	r := Row{Line: n, Cells: SplitCells(line)}
	get := func(i int) string {
		if i < len(r.Cells) {
			return r.Cells[i]
		}
		return ""
	}
	if text, target, ok := plan.SplitLink(get(0)); ok {
		r.Title, r.Link, r.LinkOK = Unescape(text), target, true
	}
	r.Date = get(1)
	r.Status = Unescape(get(2))
	r.Decision = Unescape(get(3))
	return r
}
