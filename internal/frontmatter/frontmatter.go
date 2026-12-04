// Package frontmatter parses the small YAML subset planning documents use in
// their front matter (plan 20261027_02, decision 5):
//
//   - key: value at column 0, key matching [a-z_]+;
//   - a value is a plain scalar, a double-quoted scalar (\" and \\ escapes,
//     may span lines), [] for an empty list, or empty followed by a list;
//   - a key's value or a list item may also be a block scalar, > or >-
//     (folded) or | or |- (literal), on the lines indented below it
//     (CHANGES.md, 2026-12-04 13:30 and 18:46 EST); values are trimmed, so
//     neither form ends in a line break;
//   - list items start with "- " at any indent above 0 and continue on lines
//     indented more than their "-", joined with single spaces;
//   - # comment lines and blank lines are skipped.
//
// Anything else is an error with its line number.
package frontmatter

import (
	"fmt"
	"regexp"
	"strings"
)

// Value is one key's value: a scalar, or a list when IsList.
type Value struct {
	Scalar string
	List   []string
	IsList bool
	Line   int // the key's line, 1-based in the file
}

// Strings returns the value as a list: a list as it is, a scalar as one
// item, an empty scalar as none.
func (v Value) Strings() []string {
	if v.IsList {
		return v.List
	}
	if v.Scalar == "" {
		return nil
	}
	return []string{v.Scalar}
}

// Doc is the parsed front matter, keys in file order.
type Doc struct {
	Keys   []string
	Values map[string]Value
}

// Error is a parse error at a line of the file.
type Error struct {
	Line int
	Msg  string
}

func (e *Error) Error() string { return fmt.Sprintf("line %d: %s", e.Line, e.Msg) }

var (
	keyRE  = regexp.MustCompile(`^([a-z_]+):(?:[ \t]+(.*))?$`)
	itemRE = regexp.MustCompile(`^([ \t]+)-(?:[ \t]+(.*))?$`)
	// blockRE is a block scalar's header; > and | with an indentation
	// indicator or + stay outside the subset.
	blockRE = regexp.MustCompile(`^[>|]-?$`)
)

// Parse reads the lines between the two --- lines. first is the file line
// number of lines[0].
func Parse(lines []string, first int) (*Doc, error) {
	p := &parser{lines: lines, first: first}
	return p.parse()
}

type parser struct {
	lines []string
	first int
	i     int
}

func (p *parser) lineNo() int { return p.first + p.i }

func (p *parser) errf(format string, a ...any) error {
	return &Error{Line: p.lineNo(), Msg: fmt.Sprintf(format, a...)}
}

func skippable(line string) bool {
	t := strings.TrimSpace(line)
	return t == "" || strings.HasPrefix(t, "#")
}

func indent(line string) int {
	return len(line) - len(strings.TrimLeft(line, " \t"))
}

func (p *parser) parse() (*Doc, error) {
	d := &Doc{Values: map[string]Value{}}
	for p.i < len(p.lines) {
		line := p.lines[p.i]
		if skippable(line) {
			p.i++
			continue
		}
		m := keyRE.FindStringSubmatch(line)
		if m == nil {
			if indent(line) > 0 {
				return nil, p.errf("indented line outside a list or scalar: %q", strings.TrimSpace(line))
			}
			return nil, p.errf("not a key: value line: %q", line)
		}
		key, rest := m[1], strings.TrimSpace(m[2])
		if _, dup := d.Values[key]; dup {
			return nil, p.errf("key %q given twice", key)
		}
		v := Value{Line: p.lineNo()}
		p.i++
		switch {
		case rest == "[]":
			v.IsList = true
			v.List = []string{}
		case blockRE.MatchString(rest):
			s, err := p.block(rest[0] == '>', 0)
			if err != nil {
				return nil, err
			}
			v.Scalar = s
		case rest == "":
			items, err := p.list()
			if err != nil {
				return nil, err
			}
			if items != nil {
				v.IsList = true
				v.List = items
			}
		default:
			s, err := p.scalar(rest, 0)
			if err != nil {
				return nil, err
			}
			v.Scalar = s
		}
		d.Keys = append(d.Keys, key)
		d.Values[key] = v
	}
	return d, nil
}

// list reads the items after an empty value; nil when none follow.
func (p *parser) list() ([]string, error) {
	var items []string
	for p.i < len(p.lines) {
		line := p.lines[p.i]
		if skippable(line) {
			p.i++
			continue
		}
		m := itemRE.FindStringSubmatch(line)
		if m == nil {
			if indent(line) > 0 {
				return nil, p.errf("indented line that is not a list item: %q", strings.TrimSpace(line))
			}
			break
		}
		dash := len(m[1])
		p.i++
		item := strings.TrimSpace(m[2])
		if blockRE.MatchString(item) {
			s, err := p.block(item[0] == '>', dash)
			if err != nil {
				return nil, err
			}
			items = append(items, s)
			continue
		}
		s, err := p.scalar(item, dash)
		if err != nil {
			return nil, err
		}
		items = append(items, s)
	}
	return items, nil
}

// scalar reads a value starting with first, continued on following lines
// indented more than base.
func (p *parser) scalar(first string, base int) (string, error) {
	if strings.HasPrefix(first, `"`) {
		return p.quoted(first[1:], base)
	}
	if first != "" {
		switch first[0] {
		case '[', '{', '|', '>', '&', '*', '!', '\'':
			return "", &Error{Line: p.lineNo() - 1, Msg: fmt.Sprintf("value outside the YAML subset: %q", first)}
		}
	}
	parts := []string{first}
	for p.i < len(p.lines) {
		line := p.lines[p.i]
		if strings.TrimSpace(line) == "" || indent(line) <= base {
			break
		}
		parts = append(parts, strings.TrimSpace(line))
		p.i++
	}
	return strings.TrimSpace(strings.Join(parts, " ")), nil
}

// block reads a block scalar: the lines after its key or item indented
// more than base, folded when folded, otherwise literal.
func (p *parser) block(folded bool, base int) (string, error) {
	var lines []string // without the block's indent; "" for blank lines
	ind := -1
	for p.i < len(p.lines) {
		line := p.lines[p.i]
		if strings.TrimSpace(line) == "" {
			lines = append(lines, "")
			p.i++
			continue
		}
		k := indent(line)
		if k <= base {
			break
		}
		if ind < 0 {
			ind = k
		} else if k < ind {
			return "", p.errf("line indented less than the block scalar's first line: %q", strings.TrimSpace(line))
		}
		lines = append(lines, strings.TrimRight(line[ind:], " \t"))
		p.i++
	}
	// Trailing blank lines belong to whatever follows.
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
		p.i--
	}
	if !folded {
		return strings.TrimSpace(strings.Join(lines, "\n")), nil
	}
	var b strings.Builder
	more := func(l string) bool { return l != "" && indent(l) > 0 }
	prev, blanks := "", 0
	for _, l := range lines {
		if l == "" {
			blanks++
			continue
		}
		if b.Len() > 0 {
			switch {
			case blanks > 0 && !more(prev) && !more(l):
				b.WriteString(strings.Repeat("\n", blanks))
			case blanks > 0:
				b.WriteString(strings.Repeat("\n", blanks+1))
			case more(prev) || more(l):
				b.WriteByte('\n')
			default:
				b.WriteByte(' ')
			}
		}
		b.WriteString(l)
		prev, blanks = l, 0
	}
	return strings.TrimSpace(b.String()), nil
}

// quoted reads a double-quoted scalar whose text after the opening quote
// starts with rest, across lines until the closing quote.
func (p *parser) quoted(rest string, base int) (string, error) {
	start := p.lineNo() - 1
	var b strings.Builder
	text := rest
	for {
		for j := 0; j < len(text); j++ {
			c := text[j]
			switch c {
			case '\\':
				if j+1 >= len(text) {
					return "", &Error{Line: start, Msg: "a backslash at the end of a line in a quoted scalar"}
				}
				j++
				switch text[j] {
				case '"', '\\':
					b.WriteByte(text[j])
				default:
					return "", &Error{Line: p.lineNo() - 1, Msg: fmt.Sprintf(`escape \%c outside the YAML subset (only \" and \\)`, text[j])}
				}
			case '"':
				if after := strings.TrimSpace(text[j+1:]); after != "" {
					return "", &Error{Line: p.lineNo() - 1, Msg: fmt.Sprintf("text after a quoted scalar: %q", after)}
				}
				return b.String(), nil
			default:
				b.WriteByte(c)
			}
		}
		if p.i >= len(p.lines) {
			return "", &Error{Line: start, Msg: "quoted scalar not closed"}
		}
		next := p.lines[p.i]
		if strings.TrimSpace(next) != "" && indent(next) <= base {
			return "", &Error{Line: start, Msg: "quoted scalar not closed before the next key or item"}
		}
		p.i++
		b.WriteByte(' ')
		text = strings.TrimSpace(next)
	}
}
