package check

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
)

// Paths of the Claude configuration, as reported.
const (
	CanonicalRulesName = "~/src/rules/rules/CRITICAL_RULES.md"
	ClaudeRulesName    = "~/.claude/rules/CRITICAL_RULES.md"
	ClaudeSkillName    = "~/.claude/skills/tpt"
)

// Claude reports, as warnings, how the Claude configuration under home
// stands against the canonical rules (CHANGES.md, 2026-11-12 13:43 EST).
// Problems name their files as ~/... paths. Nothing is reported when home
// has no canonical rules checkout, so other machines and CI stay quiet.
func Claude(home string) *Report {
	r := &Report{}
	if home == "" {
		return r
	}
	canonical := filepath.Join(home, "src", "rules", "rules", "CRITICAL_RULES.md")
	want, err := os.ReadFile(canonical)
	if err != nil {
		return r
	}
	target := filepath.Join(home, ".claude", "rules", "CRITICAL_RULES.md")
	have, err := os.ReadFile(target)
	switch {
	case errors.Is(err, os.ErrNotExist):
		r.add("CLAUDE_RULES_MISSING", Warning, ClaudeRulesName, 0,
			"your Claude configuration has no rules: %s is missing; run tpt install", ClaudeRulesName)
	case err != nil:
		r.add("CLAUDE_RULES_STALE", Warning, ClaudeRulesName, 0,
			"your Claude configuration is not using the current rules: %v", err)
	case !bytes.Equal(have, want):
		r.add("CLAUDE_RULES_STALE", Warning, ClaudeRulesName, 0,
			"your Claude configuration is not using the current rules: %s differs from %s; reconcile it, then run tpt install",
			ClaudeRulesName, CanonicalRulesName)
	case !linksTo(target, canonical):
		r.add("CLAUDE_RULES_COPY", Warning, ClaudeRulesName, 0,
			"%s is a copy of the current rules, not a link to %s, so it will fall behind; run tpt install",
			ClaudeRulesName, CanonicalRulesName)
	}
	skill := filepath.Join(home, ".claude", "skills", "tpt", "SKILL.md")
	if _, err := os.Stat(skill); err != nil {
		r.add("CLAUDE_SKILL_MISSING", Warning, ClaudeSkillName, 0,
			"Claude Code has no tpt skill: %s/SKILL.md is missing; run tpt install --skill in tpt's repository", ClaudeSkillName)
	}
	return r
}

// linksTo reports whether p is a symlink to target.
func linksTo(p, target string) bool {
	to, err := os.Readlink(p)
	if err != nil {
		return false
	}
	if !filepath.IsAbs(to) {
		to = filepath.Join(filepath.Dir(p), to)
	}
	return filepath.Clean(to) == filepath.Clean(target)
}

// Merge appends other's problems to r.
func (r *Report) Merge(other *Report) {
	r.Problems = append(r.Problems, other.Problems...)
}

// Warn adds a warning.
func (r *Report) Warn(code, file, format string, a ...any) {
	r.add(code, Warning, file, 0, format, a...)
}
