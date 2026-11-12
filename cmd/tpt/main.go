// Command tpt (tmzt's planning tool) lists, reads and checks the planning
// documents kept under tmeade's critical rules, without changing them.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"github.com/tmzt/tpt/internal/clock"
	"github.com/tmzt/tpt/internal/repo"
)

// Exit codes (plan 20261027_02, decision 14).
const (
	exitOK      = 0
	exitProblem = 1 // checks found errors, or with --strict warnings
	exitUsage   = 2 // usage, no match, or an ambiguous <name>
	exitParse   = 3 // a document could not be parsed
	exitEnv     = 4 // environment: no work tree, a file not readable
)

// schema is the version of every --json shape.
const schema = 1

// cliError is an error with its exit code and JSON code.
type cliError struct {
	exit       int
	code       string
	msg        string
	candidates []string
}

func (e *cliError) Error() string { return e.msg }

func usageErr(format string, a ...any) error {
	return &cliError{exit: exitUsage, code: "USAGE", msg: fmt.Sprintf(format, a...)}
}

func envErr(err error) error {
	return &cliError{exit: exitEnv, code: "ENVIRONMENT", msg: err.Error()}
}

// env is everything tpt takes from the process, so tests can replace it.
type env struct {
	stdout, stderr io.Writer
	now            func() time.Time
	local          *time.Location
	getenv         func(string) string
	cwd            string
}

// app is one run of tpt.
type app struct {
	env
	dir      string // the directory tpt behaves as if started in (-C)
	json     bool
	offset   string
	rootPath string
	strict   bool // --strict: warnings exit 1
}

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "tpt:", err)
		os.Exit(exitEnv)
	}
	os.Exit(run(os.Args[1:], env{
		stdout: os.Stdout,
		stderr: os.Stderr,
		now:    time.Now,
		local:  time.Local,
		getenv: os.Getenv,
		cwd:    cwd,
	}))
}

// command is one subcommand: its flags and what it does with them.
type command struct {
	summary string
	usage   string
	shape   string // the --json shape it prints, as named by tpt help json
	flags   func(fs *flag.FlagSet)
	run     func(a *app, fs *flag.FlagSet, args []string) error
}

// commands maps "plans list", "check" and so on to their commands.
var commands = map[string]*command{}

func init() {
	commands["version"] = &command{
		summary: "print tpt's module version and VCS revision",
		usage:   "tpt version",
		run:     runVersion,
	}
	commands["help"] = &command{
		summary: "print help, or with json the --json shapes",
		usage:   "tpt help [json | <command>]",
		run:     runHelp,
	}
}

// groups are the commands that take a further word.
var groups = map[string]bool{"plans": true, "changes": true}

func run(args []string, e env) int {
	a := &app{env: e, dir: e.cwd}
	a.json = wantsJSON(args)
	err := a.dispatch(args)
	if err == nil {
		return exitOK
	}
	var ce *cliError
	if !errors.As(err, &ce) {
		ce = &cliError{exit: exitEnv, code: "ENVIRONMENT", msg: err.Error()}
	}
	if ce.exit == exitOK || ce.code == "" {
		// A command that already reported its own result, such as a check
		// that found problems.
		return ce.exit
	}
	if a.json {
		cands := ce.candidates
		if cands == nil {
			cands = []string{}
		}
		a.writeJSON(map[string]any{"schema": schema, "error": map[string]any{
			"code": ce.code, "message": ce.msg, "candidates": cands,
		}})
	} else {
		fmt.Fprintln(a.stderr, "tpt:", ce.msg)
		for _, c := range ce.candidates {
			fmt.Fprintln(a.stderr, "  "+c)
		}
	}
	return ce.exit
}

// wantsJSON looks for --json before any "--", so that errors found before a
// command's flags are parsed are still printed as JSON.
func wantsJSON(args []string) bool {
	for _, x := range args {
		if x == "--" {
			return false
		}
		if x == "--json" || x == "-json" || x == "--json=true" {
			return true
		}
	}
	return false
}

// dispatch reads the global options, then runs the subcommand.
func (a *app) dispatch(args []string) error {
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		opt := args[0]
		switch {
		case opt == "-C":
			if len(args) < 2 {
				return usageErr("-C needs a directory")
			}
			if err := a.changeDir(args[1]); err != nil {
				return err
			}
			args = args[2:]
			continue
		case opt == "--json" || opt == "-json":
			a.json = true
		case opt == "--time-offset" || opt == "-time-offset":
			if len(args) < 2 {
				return usageErr("--time-offset needs a value")
			}
			a.offset = args[1]
			args = args[2:]
			continue
		case strings.HasPrefix(opt, "--time-offset="):
			a.offset = strings.TrimPrefix(opt, "--time-offset=")
		case opt == "-h" || opt == "--help":
			return runHelp(a, nil, nil)
		default:
			return usageErr("unknown option %s (tpt help lists the commands)", opt)
		}
		args = args[1:]
	}
	if len(args) == 0 {
		a.printUsage(a.stderr)
		return &cliError{exit: exitUsage}
	}
	name := args[0]
	args = args[1:]
	if groups[name] {
		if len(args) == 0 || strings.HasPrefix(args[0], "-") {
			return usageErr("tpt %s needs a subcommand: %s", name, strings.Join(groupMembers(name), ", "))
		}
		name += " " + args[0]
		args = args[1:]
	}
	cmd, ok := commands[name]
	if !ok {
		return &cliError{exit: exitUsage, code: "UNKNOWN_COMMAND", msg: fmt.Sprintf("unknown command %q (tpt help lists the commands)", name)}
	}
	fs := flag.NewFlagSet("tpt "+name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.BoolVar(&a.json, "json", a.json, "print one JSON object")
	fs.StringVar(&a.offset, "time-offset", a.offset, "compute today at this offset (UTC, ±HH:MM)")
	if cmd.flags != nil {
		cmd.flags(fs)
	}
	flags, pos, err := splitArgs(fs, args)
	if err != nil {
		return err
	}
	if err := fs.Parse(flags); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			a.printCommandHelp(name, cmd)
			return nil
		}
		return usageErr("%s: %v", name, err)
	}
	return cmd.run(a, fs, pos)
}

// changeDir applies one -C, as git does: a relative dir is taken from the
// directory before it, and "" changes nothing.
func (a *app) changeDir(dir string) error {
	if dir == "" {
		return nil
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(a.dir, dir)
	}
	st, err := os.Stat(dir)
	if err != nil {
		return envErr(fmt.Errorf("-C %s: %v", dir, err))
	}
	if !st.IsDir() {
		return envErr(fmt.Errorf("-C %s: not a directory", dir))
	}
	a.dir = filepath.Clean(dir)
	return nil
}

// splitArgs separates flags from positional arguments so that flags may come
// before or after them; "--" ends flags.
func splitArgs(fs *flag.FlagSet, args []string) (flags, pos []string, err error) {
	for i := 0; i < len(args); i++ {
		x := args[i]
		if x == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if len(x) < 2 || x[0] != '-' {
			pos = append(pos, x)
			continue
		}
		name := strings.TrimLeft(x, "-")
		if eq := strings.IndexByte(name, '='); eq >= 0 {
			name = name[:eq]
			if name == "C" {
				return nil, nil, usageErr("-C goes before the command, as in git: tpt -C <dir> %s", strings.TrimPrefix(fs.Name(), "tpt "))
			}
			flags = append(flags, x)
			continue
		}
		if name == "C" {
			return nil, nil, usageErr("-C goes before the command, as in git: tpt -C <dir> %s", strings.TrimPrefix(fs.Name(), "tpt "))
		}
		flags = append(flags, x)
		f := fs.Lookup(name)
		if f == nil {
			continue // fs.Parse reports it
		}
		if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
			continue
		}
		if i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	return flags, pos, nil
}

// root finds the repository root from the -C directory, once.
func (a *app) root() (string, error) {
	if a.rootPath != "" {
		return a.rootPath, nil
	}
	r, err := repo.FindRoot(a.dir)
	if err != nil {
		if errors.Is(err, repo.ErrNoWorkTree) {
			return "", &cliError{exit: exitEnv, code: "NO_WORK_TREE", msg: fmt.Sprintf("%s: %v", a.dir, err)}
		}
		return "", envErr(err)
	}
	a.rootPath = r
	return r, nil
}

// zone is the zone today is computed in.
func (a *app) zone() (*time.Location, error) {
	loc, err := clock.Zone(a.offset, a.getenv, a.local)
	if err != nil {
		return nil, usageErr("%v", err)
	}
	return loc, nil
}

// today is the date used by NN alone, --since and --until.
func (a *app) today() (string, error) {
	loc, err := a.zone()
	if err != nil {
		return "", err
	}
	return clock.Today(a.now(), loc), nil
}

// abs resolves a path argument against the -C directory.
func (a *app) abs(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home := a.getenv("HOME"); home != "" {
			return filepath.Join(home, p[2:])
		}
	}
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(a.dir, p)
}

func (a *app) writeJSON(v any) {
	enc := json.NewEncoder(a.stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func noArgs(name string, args []string) error {
	if len(args) > 0 {
		return usageErr("%s takes no arguments, got %q", name, args[0])
	}
	return nil
}

func runVersion(a *app, _ *flag.FlagSet, args []string) error {
	if err := noArgs("version", args); err != nil {
		return err
	}
	version, revision, modified := "(devel)", "", false
	if bi, ok := debug.ReadBuildInfo(); ok {
		if bi.Main.Version != "" {
			version = bi.Main.Version
		}
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				revision = s.Value
			case "vcs.modified":
				modified = s.Value == "true"
			}
		}
	}
	if a.json {
		var rev any
		if revision != "" {
			rev = revision
		}
		a.writeJSON(map[string]any{"schema": schema, "version": version, "revision": rev, "modified": modified})
		return nil
	}
	line := "tpt " + version
	if revision != "" {
		line += " " + revision
		if modified {
			line += " (modified)"
		}
	}
	fmt.Fprintln(a.stdout, line)
	return nil
}

func groupMembers(group string) []string {
	var out []string
	for name := range commands {
		if g, sub, ok := strings.Cut(name, " "); ok && g == group {
			out = append(out, sub)
		}
	}
	sort.Strings(out)
	return out
}

func (a *app) printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: tpt [-C <dir>]... [--time-offset <offset>] [--json] <command> [<args>]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Lists, reads and checks the planning documents of the work tree tpt is")
	fmt.Fprintln(w, "started in (or -C <dir>, as in git), without changing them.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "commands:")
	names := make([]string, 0, len(commands))
	for name := range commands {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Fprintf(w, "  %-14s %s\n", name, commands[name].summary)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "common flags: --json, --time-offset <UTC|±HH:MM> (or TPT_TIME_OFFSET)")
	fmt.Fprintln(w, "exit codes: 0 ok, 1 problems found, 2 usage or no match, 3 parse, 4 environment")
}

func (a *app) printCommandHelp(name string, cmd *command) {
	fmt.Fprintln(a.stdout, "usage:", cmd.usage)
	fmt.Fprintln(a.stdout)
	fmt.Fprintln(a.stdout, cmd.summary)
	if cmd.shape != "" {
		fmt.Fprintf(a.stdout, "\n--json prints %s (see tpt help json).\n", cmd.shape)
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	if cmd.flags != nil {
		cmd.flags(fs)
	}
	fs.SetOutput(a.stdout)
	fmt.Fprintln(a.stdout)
	fs.PrintDefaults()
}

func runHelp(a *app, _ *flag.FlagSet, args []string) error {
	if len(args) == 0 {
		a.printUsage(a.stdout)
		return nil
	}
	topic := strings.Join(args, " ")
	if topic == "json" {
		fmt.Fprint(a.stdout, jsonHelp)
		return nil
	}
	if cmd, ok := commands[topic]; ok {
		a.printCommandHelp(topic, cmd)
		return nil
	}
	return usageErr("no help for %q", topic)
}
