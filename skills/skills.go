// Package skills holds tpt's Claude Code skill, embedded in the binary so
// that tpt install --skill needs no checkout of this repository.
package skills

import _ "embed"

// TPT is skills/tpt/SKILL.md.
//
//go:embed tpt/SKILL.md
var TPT []byte
