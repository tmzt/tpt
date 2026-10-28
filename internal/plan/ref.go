package plan

import (
	"os"
	"path/filepath"
	"strings"
)

// StatusBy is a resolved "(by <ref>)" (plan 20261027_02, decision 6).
type StatusBy struct {
	Ref      string `json:"ref"`
	File     string `json:"file"` // relative to the root, ../ when external
	External bool   `json:"external"`
	Exists   bool   `json:"exists"`
}

// SplitLink returns the text and target of a Markdown link "[text](target)",
// with ok false when s is not one.
func SplitLink(s string) (text, target string, ok bool) {
	if !strings.HasPrefix(s, "[") || !strings.HasSuffix(s, ")") {
		return "", "", false
	}
	i := strings.LastIndex(s, "](")
	if i < 0 {
		return "", "", false
	}
	return s[1:i], s[i+2 : len(s)-1], true
}

// ResolveRef resolves a status reference: a Markdown link's target, then a
// base name or file name in docs/design/, or a path containing / relative to
// the root, which may leave it.
func ResolveRef(root, ref string) StatusBy {
	target := strings.TrimSpace(ref)
	if _, t, ok := SplitLink(target); ok {
		target = t
	}
	var path string
	switch {
	case filepath.IsAbs(target):
		path = filepath.Clean(target)
	case strings.Contains(target, "/"):
		path = filepath.Join(root, target)
	default:
		if !strings.HasSuffix(target, ".md") {
			target += ".md"
		}
		path = filepath.Join(root, DesignDir, target)
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		rel = path
	}
	rel = filepath.ToSlash(rel)
	by := StatusBy{Ref: ref, File: rel, External: rel == ".." || strings.HasPrefix(rel, "../") || filepath.IsAbs(rel)}
	if st, err := os.Stat(path); err == nil && st.Mode().IsRegular() {
		by.Exists = true
	}
	return by
}
