package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tmzt/tpt/internal/changes"
	"github.com/tmzt/tpt/internal/check"
	"github.com/tmzt/tpt/internal/clock"
)

func init() {
	commands["changes list"] = &command{
		summary: "list CHANGES.md entries with their exact timestamps",
		usage:   "tpt changes list [--since DATE] [--match TEXT] [--json]",
		shape:   "changes list",
		flags: func(fs *flag.FlagSet) {
			fs.String("since", "", "keep entries dated on or after DATE (YYYY-MM-DD, today, -<n>d)")
			fs.String("match", "", "keep subjects containing TEXT (case-insensitive)")
		},
		run: runChangesList,
	}
	commands["check"] = &command{
		summary: "check docs/design/, the README table and CHANGES.md against the rules",
		usage:   "tpt check [--strict] [--json]",
		shape:   "check",
		flags:   strictFlag,
		run:     runCheck,
	}
	commands["check-agents"] = &command{
		summary: "check that AGENTS.md starts with the canonical rules text",
		usage:   "tpt check-agents [--source PATH] [--diff] [--strict] [--json]",
		shape:   "check-agents",
		flags: func(fs *flag.FlagSet) {
			fs.String("source", "", "the rules text (default ~/src/rules/rules/CRITICAL_RULES.md, else ~/.claude/rules/CRITICAL_RULES.md)")
			fs.Bool("diff", false, "add a unified diff of each differing section")
			strictFlag(fs)
		},
		run: runCheckAgents,
	}
}

// strictFlag adds --strict, which makes warnings exit 1.
func strictFlag(fs *flag.FlagSet) {
	fs.Bool("strict", false, "exit 1 on warnings too")
}

// setStrict reads --strict into a.strict.
func (a *app) setStrict(fs *flag.FlagSet) {
	a.strict = fs.Lookup("strict").Value.String() == "true"
}

// claude adds the Claude configuration warnings to r.
func (a *app) claude(r *check.Report) {
	r.Merge(check.Claude(a.getenv("HOME")))
}

type entryJSON struct {
	Line      int      `json:"line"`
	Timestamp string   `json:"timestamp"`
	Time      *string  `json:"time"`
	Subject   string   `json:"subject"`
	Plans     []string `json:"plans"`
}

func runChangesList(a *app, fs *flag.FlagSet, args []string) error {
	if err := noArgs("changes list", args); err != nil {
		return err
	}
	match := strings.ToLower(fs.Lookup("match").Value.String())
	var since string
	if v := fs.Lookup("since").Value.String(); v != "" {
		today, err := a.today()
		if err != nil {
			return err
		}
		if since, err = clock.DateArg(v, today); err != nil {
			return usageErr("--since: %v", err)
		}
	}
	root, err := a.root()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(root, "CHANGES.md"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return envErr(err)
	}
	log := changes.Parse(string(data), a.local)
	entries := []entryJSON{}
	for _, e := range log.Entries {
		if since != "" && e.Timestamp.Day < since {
			continue
		}
		if match != "" && !strings.Contains(strings.ToLower(e.Subject), match) {
			continue
		}
		entries = append(entries, entryJSON{
			Line: e.Line, Timestamp: e.Timestamp.Text, Time: strOrNull(e.Timestamp.RFC3339()),
			Subject: e.Subject, Plans: e.Plans,
		})
	}
	if a.json {
		a.writeJSON(map[string]any{"schema": schema, "entries": entries})
		return nil
	}
	for _, e := range entries {
		fmt.Fprintf(a.stdout, "%s  %d  %s\n", e.Timestamp, e.Line, e.Subject)
	}
	return nil
}

type problemJSON struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	File     string `json:"file"`
	Line     *int   `json:"line"`
	Message  string `json:"message"`
}

type sectionJSON struct {
	Heading string  `json:"heading"`
	State   string  `json:"state"`
	Diff    *string `json:"diff"`
}

// report prints a check's result and returns the exit status: nil when
// there are no errors, and with --strict no warnings.
func (a *app) report(r *check.Report, sections []sectionJSON) error {
	errs, warns := r.Counts()
	ok := errs == 0 && !(a.strict && warns > 0)
	if a.json {
		ps := []problemJSON{}
		for _, p := range r.Problems {
			pj := problemJSON{Code: p.Code, Severity: p.Severity, File: p.File, Message: p.Message}
			if p.Line > 0 {
				line := p.Line
				pj.Line = &line
			}
			ps = append(ps, pj)
		}
		out := map[string]any{"schema": schema, "ok": ok, "errors": errs, "warnings": warns, "problems": ps}
		if sections != nil {
			out["sections"] = sections
		}
		a.writeJSON(out)
	} else {
		for _, p := range r.Problems {
			loc := p.File
			if p.Line > 0 {
				loc = fmt.Sprintf("%s:%d", p.File, p.Line)
			}
			fmt.Fprintf(a.stdout, "%s: %s %s: %s\n", loc, p.Severity, p.Code, p.Message)
		}
		for _, s := range sections {
			if s.State == "same" {
				continue
			}
			fmt.Fprintf(a.stdout, "section %s: %s\n", s.Heading, s.State)
			if s.Diff != nil {
				fmt.Fprint(a.stdout, *s.Diff)
			}
		}
		fmt.Fprintf(a.stdout, "%d errors, %d warnings\n", errs, warns)
	}
	if !ok {
		return &cliError{exit: exitProblem}
	}
	return nil
}

func runCheck(a *app, fs *flag.FlagSet, args []string) error {
	if err := noArgs("check", args); err != nil {
		return err
	}
	a.setStrict(fs)
	root, err := a.root()
	if err != nil {
		return err
	}
	r, err := check.Project(root, a.local)
	if err != nil {
		return envErr(err)
	}
	a.claude(r)
	return a.report(r, nil)
}

// rulesSource is --source, else the canonical copy, else the installed one.
func (a *app) rulesSource(flagValue string) (string, error) {
	if flagValue != "" {
		return a.abs(flagValue), nil
	}
	home := a.getenv("HOME")
	if home == "" {
		return "", envErr(errors.New("HOME is not set; give --source"))
	}
	for _, p := range []string{
		filepath.Join(home, "src", "rules", "rules", "CRITICAL_RULES.md"),
		filepath.Join(home, ".claude", "rules", "CRITICAL_RULES.md"),
	} {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", envErr(errors.New("no rules text in ~/src/rules/rules/ or ~/.claude/rules/; give --source"))
}

// tilde writes a path under HOME as ~/...
func (a *app) tilde(p string) string {
	if home := a.getenv("HOME"); home != "" && strings.HasPrefix(p, home+string(filepath.Separator)) {
		return "~" + p[len(home):]
	}
	return p
}

func runCheckAgents(a *app, fs *flag.FlagSet, args []string) error {
	if err := noArgs("check-agents", args); err != nil {
		return err
	}
	a.setStrict(fs)
	withDiff := fs.Lookup("diff").Value.String() == "true"
	given := fs.Lookup("source").Value.String()
	src, err := a.rulesSource(given)
	if err != nil {
		return err
	}
	name := a.tilde(src)
	if given != "" {
		name = given
	}
	fallback := &check.Report{}
	if given == "" && name == check.ClaudeRulesName {
		fallback.Warn("CLAUDE_RULES_FALLBACK", name,
			"no %s; checking against your Claude configuration's copy, which may not be the current rules", check.CanonicalRulesName)
	}
	source, err := os.ReadFile(src)
	if err != nil {
		return envErr(err)
	}
	root, err := a.root()
	if err != nil {
		return err
	}
	agents, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if errors.Is(err, os.ErrNotExist) {
		r := &check.Report{Problems: []check.Problem{{Code: "AGENTS_MISSING", Severity: check.Error, File: "AGENTS.md", Message: "no AGENTS.md"}}}
		r.Merge(fallback)
		a.claude(r)
		return a.report(r, []sectionJSON{})
	}
	if err != nil {
		return envErr(err)
	}
	r, states := check.Agents(string(source), string(agents), name, withDiff)
	r.Merge(fallback)
	a.claude(r)
	sections := []sectionJSON{}
	for _, s := range states {
		sj := sectionJSON{Heading: s.Heading, State: s.State}
		if s.Diff != "" {
			d := s.Diff
			sj.Diff = &d
		}
		sections = append(sections, sj)
	}
	return a.report(r, sections)
}
