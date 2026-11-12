## 2026-10-28 19:43 EDT — tpt's read-only side is built first; the write side waits

Plan: [tpt queries, listing, reading and checking planning documents without changing them](docs/design/20261027_02_TPT_QUERY_PLAN.md),
[tpt transactions, writing new plans, amendments, status changes and CHANGES.md entries as the rules allow](docs/design/20261027_03_TPT_TRANSACTIONS_PLAN.md)

- Plan 01 is superseded before implementation and split in two, on the
  owner's approval (2026-10-28).
- Plan 02, the query side, is implemented now, step by step, one commit
  per step. `-C` works as it does in git (its 19:42 EDT amendment).
- Plan 03, the write side, stays `Draft`: nothing in it is built until the
  owner moves it to implementation.

## 2026-10-28 19:59 EDT — plan 20261027_02, steps 1–6: small departures

Plan: [tpt queries, listing, reading and checking planning documents without changing them](docs/design/20261027_02_TPT_QUERY_PLAN.md)

- Decision 13, step 6: `tpt install --skill` links only the skill, not
  the rules as well, so the skill can be installed while the rules link is
  refused.
- Decision 9 and the 19:42 EDT amendment: `--json` and `--time-offset`
  are also accepted before the command, beside `-C`; a path argument
  starting `~/` is taken from `HOME`.
- Decision 5: a backtick fence whose info string holds a backtick (such as
  a line starting ````` ``` `````) is inline code, not a fence, as in
  CommonMark. Without this, plan 02's own amendments were not found.
- Steps 5 and 6 are built and tested in a temporary `HOME`; running them
  on this machine waits for the owner's go-ahead. This machine's
  `~/.claude/rules/CRITICAL_RULES.md` is the rules text from before
  `~/src/rules` `bf8466b`, so `tpt install` refuses it with the diff.

## 2026-11-12 13:43 EST — Claude configuration problems are warnings; `--strict` makes warnings fail

Plan: [tpt queries, listing, reading and checking planning documents without changing them](docs/design/20261027_02_TPT_QUERY_PLAN.md)

A departure from decisions 11, 13 and 14, on the owner's instruction
(2026-11-12): "convert the Claude warnings to warnings instead (your Claude
configuration is not using the current rules, etc.)", then "add --strict
to make the warnings yield an exit code".

- `tpt check` and `tpt check-agents` add warnings about the Claude
  configuration, only when `~/src/rules/rules/CRITICAL_RULES.md` exists:
  `CLAUDE_RULES_STALE` (`~/.claude/rules/CRITICAL_RULES.md` differs from
  it: the Claude configuration is not using the current rules),
  `CLAUDE_RULES_COPY` (identical, but a copy, not a link),
  `CLAUDE_RULES_MISSING` and `CLAUDE_SKILL_MISSING`
  (`~/.claude/skills/tpt`).
- `tpt check-agents` warns `CLAUDE_RULES_FALLBACK` when, with no
  `--source` and no `~/src/rules`, it reads the `~/.claude` copy.
- `tpt install` no longer refuses with exit 1: a target it will not
  replace is a warning, with the diff, nothing changed, exit 0.
- `--strict` on `check`, `check-agents` and `install` makes any
  warning exit 1; with `--json`, `ok` is then false.
