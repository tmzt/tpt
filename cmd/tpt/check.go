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
		usage:   "tpt check [--json]",
		shape:   "check",
		run:     runCheck,
	}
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
// there are no errors.
func (a *app) report(r *check.Report, sections []sectionJSON) error {
	errs, warns := r.Counts()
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
		out := map[string]any{"schema": schema, "ok": errs == 0, "errors": errs, "warnings": warns, "problems": ps}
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
	if errs > 0 {
		return &cliError{exit: exitProblem}
	}
	return nil
}

func runCheck(a *app, _ *flag.FlagSet, args []string) error {
	if err := noArgs("check", args); err != nil {
		return err
	}
	root, err := a.root()
	if err != nil {
		return err
	}
	r, err := check.Project(root, a.local)
	if err != nil {
		return envErr(err)
	}
	return a.report(r, nil)
}
