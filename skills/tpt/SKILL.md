---
name: tpt
description: >-
  Find, read and check tmeade's planning documents (docs/design/ plans and
  specs, their amendments, the README decision table, CHANGES.md) with the
  tpt CLI. Use when asked which plans exist or are in implementation, what a
  plan decided, when it was amended, to cite an amendment or CHANGES.md
  timestamp, or after editing a planning document by hand.
---

# tpt, tmzt's planning tool

`tpt` reads the planning documents the critical rules define and never
changes them. Run it from anywhere inside a project's work tree, or name
another project with `-C <dir>` before the command, as with git:
`tpt -C ~/src/flankr plans list`. It is installed at `~/.local/bin/tpt`
by `GOBIN=~/.local/bin go install ./cmd/tpt` in `~/src/tpt`.

## Finding and reading plans

- `tpt plans list` lists plans and specs, oldest first, with each one's
  status and last amendment. Filters: `--status "in implementation"`
  (repeatable), `--kind plan|spec`, `--since DATE`, `--until DATE`
  (`YYYY-MM-DD`, `today`, `-7d`), `--match TEXT`, `--living`.
- `tpt plans show <name>` shows a plan's front matter, its body's headings
  and its amendments; `--body` adds the full text.
- A `<name>` is a file name or path, a base name, `YYYYMMDD_NN`, `NN` alone
  for today's plan with that number, or a unique part of the name
  (`planning_followups`). An ambiguous name lists the candidates.
- Add `--json` for one JSON object; `tpt help json` describes the shapes.

## Is this plan current?

Before citing or continuing a plan, run `tpt plans tree <name> --invert`.
It prints the plan, then each plan that superseded, retired or
consolidated it, one per line as `<relation> <plan> [<status>] <title>`.

- A plan with a parent is not the current plan for its work: read the
  parent. With `consolidated-part-by`, the plan keeps some work of its
  own, so read both.
- `tpt plans tree` with no `<name>` shows the whole project, each plan
  above the plans it replaced or gathered (`supersedes`, `retires`,
  `consolidates`, `consolidates-part`); `--prefix depth` replaces the tree
  drawing with depth numbers, and `--json` nests `children`.
- `(missing)`, `(cycle)` and `(bad status)` are problems; `tpt check`
  reports them.

## Citing times

Never recall an amendment or `CHANGES.md` time from memory:

- `tpt plans times <name>` prints the plan's date and each amendment's
  exact timestamp, line and subject.
- `tpt changes list` does the same for `CHANGES.md` entries
  (`--since`, `--match`).

## Checking

- After editing a plan, the README table or `CHANGES.md`, run `tpt check`.
  It reports names, front matter, statuses and their `(by …)` references,
  amendment order, the README table against the plans, and `CHANGES.md`
  order. Exit 1 means errors; fix those you introduced, and report the
  others to the owner rather than fixing them unasked. Warnings exit 0;
  `--strict` makes them exit 1.
- Front matter is a small YAML subset: `key: value`, double-quoted
  values, lists of `- ` items, `key: []`, and block values under `key: >`,
  `>-`, `|` or `|-`, or a list item `- >` and so on. Anything else (flow
  maps, nested lists, `>2`, `|+`) is `FM_PARSE` with its line.
- `tpt check-agents` checks that `AGENTS.md` starts with the canonical
  rules text, `~/src/rules/rules/CRITICAL_RULES.md`; `--diff` shows how
  each differing section differs.
- Both also warn when this machine's Claude configuration is not using
  the current rules (`CLAUDE_RULES_STALE`, `CLAUDE_RULES_COPY`,
  `CLAUDE_RULES_MISSING`) or has no tpt skill (`CLAUDE_SKILL_MISSING`).
  Mention these to the owner; `tpt install` fixes them only with the
  owner's go-ahead.

## Writing stays by hand

`tpt` does not create plans, write amendments, change statuses or add
`CHANGES.md` entries. Make those by hand exactly as the rules in
`AGENTS.md` describe, and only after the owner has agreed to the change
(Rule 2): timestamps from `date "+%Y-%m-%d %H:%M %Z"`, never typed, then
`tpt check`.

## Exit codes

0 ok, warnings included; 1 errors found, or with `--strict` warnings; 2
usage, no match or an ambiguous name; 3 a document could not be parsed; 4
environment (not in a work tree, a file not readable).
