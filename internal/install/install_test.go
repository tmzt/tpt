package install

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, p, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLinkDirectory(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "repo", "skills", "tpt")
	dst := filepath.Join(base, "home", ".claude", "skills", "tpt")
	write(t, filepath.Join(src, "SKILL.md"), "skill\n")
	write(t, filepath.Join(dst, "SKILL.md"), "old skill\n")
	r, err := Link(dst, src, false)
	if err != nil || r.Outcome != Refused || r.Diff == "" {
		t.Fatalf("%+v, %v", r, err)
	}
	write(t, filepath.Join(dst, "SKILL.md"), "skill\n")
	if r, err = Link(dst, src, false); err != nil || r.Outcome != Renamed {
		t.Fatalf("%+v, %v", r, err)
	}
	if r, err = Link(dst, src, false); err != nil || r.Outcome != Already {
		t.Fatalf("%+v, %v", r, err)
	}
}

func TestLinkRefusesOtherSymlinkAndExistingBackup(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "a.md")
	other := filepath.Join(base, "b.md")
	dst := filepath.Join(base, "dst.md")
	write(t, src, "x\n")
	write(t, other, "x\n")
	if err := os.Symlink(other, dst); err != nil {
		t.Fatal(err)
	}
	if r, _ := Link(dst, src, false); r.Outcome != Refused {
		t.Fatalf("%+v", r)
	}
	os.Remove(dst)
	write(t, dst, "x\n")
	write(t, dst+BackupSuffix, "older\n")
	if r, _ := Link(dst, src, false); r.Outcome != Refused {
		t.Fatalf("%+v", r)
	}
}
