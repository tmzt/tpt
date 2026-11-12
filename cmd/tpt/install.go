package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tmzt/tpt/internal/install"
)

func init() {
	commands["install"] = &command{
		summary: "link ~/.claude/rules/CRITICAL_RULES.md to the canonical rules, or with --skill the skill",
		usage:   "tpt install [--source PATH] [--dry-run] [--strict] | tpt install --skill [--dry-run] [--strict]",
		flags: func(fs *flag.FlagSet) {
			fs.String("source", "", "the rules text to link to (default ~/src/rules/rules/CRITICAL_RULES.md)")
			fs.Bool("skill", false, "link ~/.claude/skills/tpt to this repository's skills/tpt instead")
			fs.Bool("dry-run", false, "print what would be done, change nothing")
			fs.Bool("strict", false, "exit 1 when a target is left as it is, with a warning")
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
	a.setStrict(fs)
	type link struct{ target, source, lead string }
	links := []link{
		{filepath.Join(home, ".claude", "rules", "CRITICAL_RULES.md"), source, "your Claude configuration is not using the current rules"},
	}
	if fs.Lookup("skill").Value.String() == "true" {
		root, err := a.root()
		if err != nil {
			return err
		}
		skill := filepath.Join(root, "skills", "tpt")
		for _, p := range []string{filepath.Join(skill, "SKILL.md"), filepath.Join(root, "cmd", "tpt")} {
			if _, err := os.Stat(p); err != nil {
				return envErr(fmt.Errorf("--skill runs from tpt's own repository: %v", err))
			}
		}
		links = []link{{filepath.Join(home, ".claude", "skills", "tpt"), skill, "Claude Code is not using this tpt skill"}}
	}
	warned := false
	for _, l := range links {
		r, err := install.Link(l.target, l.source, dry)
		if err != nil {
			return envErr(err)
		}
		a.printInstall(r, dry, l.lead)
		warned = warned || r.Outcome == install.Refused
	}
	if warned && a.strict {
		return &cliError{exit: exitProblem}
	}
	return nil
}

// printInstall prints what Link did. A target it left as it is gets a
// warning, led by lead unless the target already holds the source.
func (a *app) printInstall(r install.Result, dry bool, lead string) {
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
		if r.Aside != "" {
			lead = "not linked"
		}
		fmt.Fprintf(a.stdout, "warning: %s: %s is %s; nothing changed. Reconcile it with %s by hand, then run tpt install again.\n", lead, target, r.Reason, source)
		if r.Diff != "" {
			fmt.Fprint(a.stdout, r.Diff)
		}
	}
}
