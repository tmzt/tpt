package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fixedNow is the instant tests run at: 21:30 EDT on 27 October 2026, which
// is already 28 October in UTC.
var fixedNow = time.Date(2026, 10, 28, 1, 30, 0, 0, time.UTC)

func testLocal(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no zone database:", err)
	}
	return loc
}

// tpt runs the command in-process from dir and returns its exit code and
// output.
func tpt(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	return tptHome(t, dir, filepath.Join(dir, "home-unused"), args...)
}

// tptHome is tpt with HOME set to home.
func tptHome(t *testing.T, dir, home string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, env{
		stdout: &out,
		stderr: &errb,
		now:    func() time.Time { return fixedNow },
		local:  testLocal(t),
		getenv: func(k string) string {
			if k == "HOME" {
				return home
			}
			return ""
		},
		cwd: dir,
	})
	return code, out.String(), errb.String()
}

func TestUnknownCommandExits2(t *testing.T) {
	code, out, _ := tpt(t, t.TempDir(), "frobnicate", "--json")
	if code != exitUsage {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(out, `"code": "UNKNOWN_COMMAND"`) {
		t.Fatalf("json error: %s", out)
	}
}

func TestVersionPrints(t *testing.T) {
	code, out, _ := tpt(t, t.TempDir(), "version")
	if code != 0 || !strings.HasPrefix(out, "tpt ") {
		t.Fatalf("exit %d, %q", code, out)
	}
}

func TestDashCComposesAsInGit(t *testing.T) {
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "src", "rules"), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &app{env: env{stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}, cwd: "/"}, dir: "/"}
	if err := a.dispatch([]string{"-C", base, "-C", "src", "-C", "", "-C", "rules", "version"}); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(base, "src", "rules"); a.dir != want {
		t.Fatalf("dir = %s, want %s", a.dir, want)
	}
	// An absolute -C replaces what came before.
	a = &app{env: env{stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}, cwd: "/"}, dir: "/"}
	if err := a.dispatch([]string{"-C", "src", "-C", base, "version"}); err == nil {
		t.Fatal("-C src from / should not exist")
	}
}

func TestDashCMissingDirExits4(t *testing.T) {
	code, _, _ := tpt(t, t.TempDir(), "-C", "nope", "version")
	if code != exitEnv {
		t.Fatalf("exit %d", code)
	}
}

func TestDashCAfterCommandExits2(t *testing.T) {
	code, _, stderr := tpt(t, t.TempDir(), "version", "-C", "x")
	if code != exitUsage || !strings.Contains(stderr, "before the command") {
		t.Fatalf("exit %d, %q", code, stderr)
	}
}

func TestBadTimeOffsetExits2(t *testing.T) {
	a := &app{env: env{getenv: func(string) string { return "" }, now: func() time.Time { return fixedNow }, local: time.UTC}, offset: "EDT"}
	if _, err := a.today(); err == nil {
		t.Fatal("EDT accepted as an offset")
	}
	a.offset = "UTC"
	if got, _ := a.today(); got != "2026-10-28" {
		t.Fatalf("today = %s", got)
	}
	a.offset = ""
	a.local = testLocal(t)
	if got, _ := a.today(); got != "2026-10-27" {
		t.Fatalf("local today = %s", got)
	}
}
