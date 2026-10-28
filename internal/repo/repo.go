// Package repo finds the root of the git work tree a command runs in.
package repo

import (
	"errors"
	"os"
	"path/filepath"
)

// ErrNoWorkTree is returned when no directory from the start up to / holds a
// .git entry.
var ErrNoWorkTree = errors.New("not inside a git work tree")

// FindRoot walks up from dir to the first directory containing .git, a
// directory in an ordinary checkout or a file in a worktree. git is not run.
func FindRoot(dir string) (string, error) {
	d, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			return d, nil
		}
		parent := filepath.Dir(d)
		if parent == d {
			return "", ErrNoWorkTree
		}
		d = parent
	}
}

// Paths are the files under a root that tpt reads.
type Paths struct {
	Root    string
	Design  string
	Readme  string
	Changes string
	Agents  string
}

// PathsOf returns the paths tpt reads under root.
func PathsOf(root string) Paths {
	return Paths{
		Root:    root,
		Design:  filepath.Join(root, "docs", "design"),
		Readme:  filepath.Join(root, "README.md"),
		Changes: filepath.Join(root, "CHANGES.md"),
		Agents:  filepath.Join(root, "AGENTS.md"),
	}
}
