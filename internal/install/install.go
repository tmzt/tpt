// Package install links files under ~/.claude to their sources (plan
// 20261027_02, decision 13). It is the only package of tpt that writes, and
// it writes only the target it is given.
package install

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/tmzt/tpt/internal/diff"
)

// Outcomes of Link.
const (
	Already = "already" // the target is already a symlink to the source
	Linked  = "linked"  // there was no target; it is now a symlink
	Renamed = "renamed" // an identical target was renamed aside, then linked
	Refused = "refused" // the target differs; nothing changed
)

// Result is what Link did, or with DryRun would do.
type Result struct {
	Outcome string
	Target  string
	Source  string
	Aside   string // with Renamed, where the old target went
	Reason  string // with Refused, what the target is instead, after "is"
	Diff    string // with Refused, how the target differs from the source
	Via     string // with WriteFile, where a symlinked directory points
}

// BackupSuffix is added to an identical target renamed aside.
const BackupSuffix = ".pre-install"

// Link makes target a symlink to source, a file or a directory. An existing
// symlink to source is left alone; an identical file or directory is renamed
// to target+BackupSuffix first; anything else is refused with its diff. With
// dryRun nothing is changed.
func Link(target, source string, dryRun bool) (Result, error) {
	r := Result{Target: target, Source: source}
	src, err := os.Stat(source)
	if err != nil {
		return r, fmt.Errorf("source %s: %w", source, err)
	}
	st, err := os.Lstat(target)
	switch {
	case errors.Is(err, os.ErrNotExist):
		r.Outcome = Linked
		if dryRun {
			return r, nil
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return r, err
		}
		return r, os.Symlink(source, target)
	case err != nil:
		return r, err
	case st.Mode()&os.ModeSymlink != 0:
		to, err := os.Readlink(target)
		if err != nil {
			return r, err
		}
		if !filepath.IsAbs(to) {
			to = filepath.Join(filepath.Dir(target), to)
		}
		if filepath.Clean(to) == filepath.Clean(source) {
			r.Outcome = Already
			return r, nil
		}
		r.Outcome, r.Reason = Refused, "a symlink to "+to
		return r, nil
	case st.IsDir() != src.IsDir():
		r.Outcome, r.Reason = Refused, "a file where a directory is wanted, or the reverse"
		return r, nil
	}
	same, d, err := compare(target, source, st.IsDir())
	if err != nil {
		return r, err
	}
	if !same {
		r.Outcome, r.Reason, r.Diff = Refused, "different from the source", d
		return r, nil
	}
	r.Aside = target + BackupSuffix
	if _, err := os.Lstat(r.Aside); err == nil {
		r.Outcome, r.Reason = Refused, "identical to the source, but "+filepath.Base(r.Aside)+" is in the way"
		return r, nil
	}
	r.Outcome = Renamed
	if dryRun {
		return r, nil
	}
	if err := os.Rename(target, r.Aside); err != nil {
		return r, err
	}
	return r, os.Symlink(source, target)
}

// compare reports whether target holds what source holds: the same bytes,
// or for directories the same files with the same bytes.
func compare(target, source string, dir bool) (bool, string, error) {
	if !dir {
		a, err := os.ReadFile(source)
		if err != nil {
			return false, "", err
		}
		b, err := os.ReadFile(target)
		if err != nil {
			return false, "", err
		}
		if bytes.Equal(a, b) {
			return true, "", nil
		}
		return false, diff.Unified(source, target, string(a), string(b)), nil
	}
	sf, err := files(source)
	if err != nil {
		return false, "", err
	}
	tf, err := files(target)
	if err != nil {
		return false, "", err
	}
	names := map[string]bool{}
	for n := range sf {
		names[n] = true
	}
	for n := range tf {
		names[n] = true
	}
	sorted := make([]string, 0, len(names))
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	var out bytes.Buffer
	for _, n := range sorted {
		a, b := sf[n], tf[n]
		if a != b {
			out.WriteString(diff.Unified(filepath.Join(source, n), filepath.Join(target, n), a, b))
		}
	}
	return out.Len() == 0, out.String(), nil
}

// files reads every regular file under dir, by path relative to it.
func files(dir string) (map[string]string, error) {
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		out[rel] = string(data)
		return nil
	})
	return out, err
}

// Written is WriteFile's outcome when it created the file.
const Written = "written"

// WriteFile makes dir/name hold data (the skill embedded in tpt). dir may
// be a directory or a symlink to one. A missing dir or file is created; a
// file holding data already is left alone; anything else is refused with
// its diff. With dryRun nothing is changed. Source is set to sourceName.
func WriteFile(dir, name string, data []byte, sourceName string, dryRun bool) (Result, error) {
	target := filepath.Join(dir, name)
	r := Result{Target: dir, Source: sourceName}
	if st, err := os.Lstat(dir); err == nil && st.Mode()&os.ModeSymlink != 0 {
		to, _ := os.Readlink(dir)
		r.Via = to
	}
	st, err := os.Stat(dir)
	switch {
	case errors.Is(err, os.ErrNotExist) && r.Via == "":
		r.Outcome = Written
		if dryRun {
			return r, nil
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return r, err
		}
		return r, os.WriteFile(target, data, 0o644)
	case err != nil:
		r.Outcome, r.Reason = Refused, "not readable: "+err.Error()
		return r, nil
	case !st.IsDir():
		r.Outcome, r.Reason = Refused, "a file where a directory is wanted"
		return r, nil
	}
	have, err := os.ReadFile(target)
	switch {
	case errors.Is(err, os.ErrNotExist):
		r.Outcome = Written
		if dryRun {
			return r, nil
		}
		return r, os.WriteFile(target, data, 0o644)
	case err != nil:
		return r, err
	case bytes.Equal(have, data):
		r.Outcome = Already
		return r, nil
	}
	r.Outcome, r.Reason = Refused, "holding a "+name+" different from "+sourceName
	r.Diff = diff.Unified(sourceName, target, string(data), string(have))
	return r, nil
}
