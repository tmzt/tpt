package repo

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFindRootFromNestedFolder(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "docs", "design")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := FindRoot(nested)
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := filepath.EvalSymlinks(root); mustEval(t, got) != want {
		t.Fatalf("root = %q, want %q", got, root)
	}
}

func TestFindRootWorktreeGitFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: /elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "a")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := FindRoot(sub)
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := filepath.EvalSymlinks(root); mustEval(t, got) != want {
		t.Fatalf("root = %q, want %q", got, root)
	}
}

func TestFindRootOutsideWorkTree(t *testing.T) {
	dir := t.TempDir()
	// The temporary directory must not itself be inside a work tree.
	if _, err := FindRoot(filepath.Dir(dir)); err == nil {
		t.Skip("temporary directory is inside a git work tree")
	}
	if _, err := FindRoot(dir); !errors.Is(err, ErrNoWorkTree) {
		t.Fatalf("err = %v, want ErrNoWorkTree", err)
	}
}

func mustEval(t *testing.T, p string) string {
	t.Helper()
	e, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return e
}
