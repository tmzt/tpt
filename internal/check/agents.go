package check

import (
	"strings"

	"github.com/tmzt/tpt/internal/diff"
	"github.com/tmzt/tpt/internal/plan"
)

// ProjectMarker follows the rules text in a project's AGENTS.md.
const ProjectMarker = "\n---\n\n# This project: "

// Section is one part of the rules: the title paragraph, then each "## "
// section.
type Section struct {
	Heading string
	Text    string
}

// Sections splits rules text at its level-2 headings outside fences.
func Sections(text string) []Section {
	var out []Section
	var fence plan.Fence
	cur := Section{}
	var lines []string
	flush := func() {
		cur.Text = strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n"
		out = append(out, cur)
	}
	for _, line := range strings.Split(text, "\n") {
		if !fence.Line(line) && strings.HasPrefix(line, "## ") {
			flush()
			cur, lines = Section{Heading: strings.TrimSpace(line)}, nil
		}
		if cur.Heading == "" && strings.HasPrefix(line, "# ") {
			cur.Heading = strings.TrimSpace(line)
		}
		lines = append(lines, line)
	}
	flush()
	if out[0].Heading == "" {
		out[0].Heading = "(title)"
	}
	return out
}

// SectionState is how AGENTS.md has one section of the rules.
type SectionState struct {
	Heading string
	State   string // same, differs or missing
	Diff    string // with diffs asked for and State differs
}

// Agents runs tpt check-agents (plan 20261027_02, decision 11): agents must
// start with source byte for byte, followed by ProjectMarker. On a mismatch
// it compares each section of source with AGENTS.md's.
func Agents(source, agents, sourceName string, withDiff bool) (*Report, []SectionState) {
	r := &Report{}
	const file = "AGENTS.md"
	if strings.HasPrefix(agents, source) {
		if !strings.HasPrefix(agents[len(source):], ProjectMarker) {
			r.add("AGENTS_NO_PROJECT_SECTION", Error, file, strings.Count(source, "\n")+1,
				"the rules text is not followed by \"---\" and \"# This project: <name>\"")
		}
		return r, nil
	}
	r.add("AGENTS_MISMATCH", Error, file, 0, "does not start with the rules text of %s", sourceName)
	rulesPart := agents
	if i := strings.Index(agents, ProjectMarker); i >= 0 {
		rulesPart = agents[:i+1]
	}
	theirs := map[string]Section{}
	for _, s := range Sections(rulesPart) {
		if _, dup := theirs[s.Heading]; !dup {
			theirs[s.Heading] = s
		}
	}
	mine := Sections(source)
	var states []SectionState
	for i, s := range mine {
		key := s.Heading
		t, ok := theirs[key]
		if i == 0 && !ok {
			// The title paragraph is compared with AGENTS.md's, whatever its
			// heading.
			t, ok = Sections(rulesPart)[0], true
		}
		st := SectionState{Heading: s.Heading}
		switch {
		case !ok:
			st.State = "missing"
			r.add("AGENTS_SECTION_MISSING", Error, file, 0, "no section %q", s.Heading)
		case t.Text == s.Text:
			st.State = "same"
		default:
			st.State = "differs"
			r.add("AGENTS_SECTION_DIFFERS", Error, file, lineOf(rulesPart, t.Text), "section %q differs from %s", s.Heading, sourceName)
			if withDiff {
				st.Diff = diff.Unified(sourceName, file, s.Text, t.Text)
			}
		}
		states = append(states, st)
	}
	return r, states
}

// lineOf is the 1-based line where part starts in text, or 0.
func lineOf(text, part string) int {
	i := strings.Index(text, strings.TrimRight(part, "\n"))
	if i < 0 {
		return 0
	}
	return strings.Count(text[:i], "\n") + 1
}
