package main

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"

	"github.com/tmzt/tpt/internal/install"
	"github.com/tmzt/tpt/skills"
)

func init() {
	commands["install"] = &command{
		summary: "link ~/.claude/rules/CRITICAL_RULES.md to the canonical rules, or with --skill write the skill",
		usage:   "tpt install [--source PATH] [--dry-run] [--strict] | tpt install --skill [--dry-run] [--strict]",
		flags: func(fs *flag.FlagSet) {
			fs.String("source", "", "the rules text to link to (default ~/src/rules/rules/CRITICAL_RULES.md)")
			fs.Bool("skill", false, "write the skill built into tpt to ~/.claude/skills/tpt/SKILL.md instead")
			fs.Bool("dry-run", false, "print what would be done, change nothing")
			fs.Bool("strict", false, "exit 1 when a target is left as it is, with a warning")
		},
		run: runInstall,
	}
}

// skillSource names the skill built into tpt, in messages.
const skillSource = "this tpt's skill"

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
		r, err := install.WriteFile(filepath.Join(home, ".claude", "skills", "tpt"), "SKILL.md", skills.TPT, skillSource, dry)
		if err != nil {
			return envErr(err)
		}
		a.printInstall(r, dry, "Claude Code is not using this tpt's skill")
		if r.Outcome == install.Refused && a.strict {
			return &cliError{exit: exitProblem}
		}
		return nil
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

// printInstall prints what Link or WriteFile did. A target left as it is
// gets a warning, led by lead unless the target already holds the source.
func (a *app) printInstall(r install.Result, dry bool, lead string) {
	target, source := a.tilde(r.Target), a.tilde(r.Source)
	would := ""
	if dry {
		would = "would be "
	}
	via := ""
	if r.Via != "" {
		via = " (a symlink to " + a.tilde(r.Via) + ")"
	}
	switch r.Outcome {
	case install.Already:
		if r.Source == skillSource {
			fmt.Fprintf(a.stdout, "%s%s: already holds %s\n", target, via, source)
			break
		}
		fmt.Fprintf(a.stdout, "%s: already a symlink to %s\n", target, source)
	case install.Written:
		fmt.Fprintf(a.stdout, "%s: SKILL.md %swritten from %s\n", target, would, source)
	case install.Linked:
		fmt.Fprintf(a.stdout, "%s: %slinked to %s\n", target, would, source)
	case install.Renamed:
		fmt.Fprintf(a.stdout, "%s: identical to %s; %srenamed to %s and linked\n", target, source, would, filepath.Base(r.Aside))
	case install.Refused:
		if r.Source == skillSource {
			fmt.Fprintf(a.stdout, "warning: %s: %s%s is %s; nothing changed. Move it aside, then run tpt install --skill again.\n", lead, target, via, r.Reason)
		} else {
			if r.Aside != "" {
				lead = "not linked"
			}
			fmt.Fprintf(a.stdout, "warning: %s: %s is %s; nothing changed. Reconcile it with %s by hand, then run tpt install again.\n", lead, target, r.Reason, source)
		}
		if r.Diff != "" {
			fmt.Fprint(a.stdout, r.Diff)
		}
	}
}
