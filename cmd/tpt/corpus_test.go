package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestCorpus runs tpt check on each project under $TPT_CORPUS that has a
// docs/design/ folder, and fails on each FM_PARSE: front matter tpt cannot
// read, whether a form outside the subset or a mistake in the plan. Other
// problems are logged. Without TPT_CORPUS it is skipped, so it reads only
// the projects on the machine it runs on (CHANGES.md, 2026-12-04 18:46 EST):
//
//	TPT_CORPUS=~/src go test ./cmd/tpt -run Corpus -v
func TestCorpus(t *testing.T) {
	dir := os.Getenv("TPT_CORPUS")
	if dir == "" {
		t.Skip("TPT_CORPUS is not set")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		root := filepath.Join(dir, e.Name())
		if st, err := os.Stat(filepath.Join(root, "docs", "design")); err != nil || !st.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, ".git")); err != nil {
			continue
		}
		t.Run(e.Name(), func(t *testing.T) {
			_, out, stderr := tpt(t, root, "check", "--json")
			var r struct {
				Problems []struct {
					Code, Severity, File, Message string
					Line                          int
				} `json:"problems"`
			}
			if err := json.Unmarshal([]byte(out), &r); err != nil {
				t.Fatalf("%v: %s%s", err, out, stderr)
			}
			other := 0
			for _, p := range r.Problems {
				if p.Code == "FM_PARSE" {
					t.Errorf("%s:%d: %s", p.File, p.Line, p.Message)
				} else {
					other++
				}
			}
			if other > 0 {
				t.Logf("%d other problems (tpt -C %s check)", other, root)
			}
		})
	}
}
