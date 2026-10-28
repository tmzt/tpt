package main

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"

	"github.com/tmzt/tpt/internal/install"
)

func init() {
	commands["install"] = &command{
		summary: "link ~/.claude/rules/CRITICAL_RULES.md to the canonical rules",
		usage:   "tpt install [--source PATH] [--dry-run]",
		flags: func(fs *flag.FlagSet) {
			fs.String("source", "", "the rules text to link to (default ~/src/rules/rules/CRITICAL_RULES.md)")
			fs.Bool("dry-run", false, "print what would be done, change nothing")
		},
		run: runInstall,
	}
}

func runInstall(a *app, fs *flag.FlagSet, args []string) error {
	if err := noArgs("install", args); err != nil {
		return err
	}
	home := a.getenv("HOME")
	if home == "" {
		return envErr(errors.New("HOME is not set"))
	}
	dry := fs.Lookup("dry-run").Value.String() == "true"
	source := filepath.Join(home, "src", "rules", "rules", "CRITICAL_RULES.md")
	if v := fs.Lookup("source").Value.String(); v != "" {
		source = a.abs(v)
	}
	links := []struct{ target, source string }{
		{filepath.Join(home, ".claude", "rules", "CRITICAL_RULES.md"), source},
	}
	refused := false
	for _, l := range links {
		r, err := install.Link(l.target, l.source, dry)
		if err != nil {
			return envErr(err)
		}
		a.printInstall(r, dry)
		refused = refused || r.Outcome == install.Refused
	}
	if refused {
		return &cliError{exit: exitProblem}
	}
	return nil
}

func (a *app) printInstall(r install.Result, dry bool) {
	target, source := a.tilde(r.Target), a.tilde(r.Source)
	would := ""
	if dry {
		would = "would be "
	}
	switch r.Outcome {
	case install.Already:
		fmt.Fprintf(a.stdout, "%s: already a symlink to %s\n", target, source)
	case install.Linked:
		fmt.Fprintf(a.stdout, "%s: %slinked to %s\n", target, would, source)
	case install.Renamed:
		fmt.Fprintf(a.stdout, "%s: identical to %s; %srenamed to %s and linked\n", target, source, would, filepath.Base(r.Aside))
	case install.Refused:
		fmt.Fprintf(a.stdout, "%s: refused, %s; nothing changed. Reconcile it with %s by hand, then run tpt install again.\n", target, r.Reason, source)
		if r.Diff != "" {
			fmt.Fprint(a.stdout, r.Diff)
		}
	}
}
