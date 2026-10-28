---
title: tpt queries, listing, reading and checking planning documents without changing them
date: 2026-10-27
status: In implementation
covers:
  - "`tpt`, a Go command-line tool, standard library only, run from any
    directory inside a project's git work tree"
  - "The read-only side: `tpt plans list` with filters, `tpt plans show`,
    `tpt plans times`, `tpt changes list`, `tpt check`, `tpt check-agents`,
    `tpt help [json]`, `tpt version`"
  - "Status references that point into another repository, as
    `~/src/rules` writes `Superseded (by ../tpt/docs/design/...)`"
  - "`--json` output, its shapes described here and in `tpt help json`"
  - "The day used for `today`: local time, or `--time-offset`"
  - "`tpt install`: `~/.claude/rules/CRITICAL_RULES.md` as a symlink to the
    canonical copy, and the skill; it writes only under `~/.claude`"
  - "A Claude Code skill, `skills/tpt/SKILL.md`, for the commands above"
  - "Not covered: any command that writes a planning document, the README
    or `CHANGES.md` (`tpt plans new`, `amend`, `status`, `changes add`:
    plan `20261027_03_TPT_TRANSACTIONS_PLAN`); running `git`; flankr
    calling the tool (flankr's own later plan)"
sources:
  - "Plan `20261027_01_TPT_PLAN` (Draft): this plan carries forward
    everything in it except `tpt plans new`, which moves to plan
    `20261027_03_TPT_TRANSACTIONS_PLAN`"
  - "`~/src/rules` plan `docs/design/20261027_01_PLANS_TOOL_PLAN.md`
    (Superseded): `changes list` (its decision 9) and the named check codes
    (its decision 10), dropped by plan 01 and restored here"
  - "Owner (2026-10-27): \"review the current plans taken from ~/src/rules
    related to this tool, adapt and split into the read-only/query side and
    the future transaction plans\"; earlier, on the rules plan: \"the main
    usage will be to list and filter plans\""
  - "`~/src/rules` at `8ed8912`: plan 01's front matter
    `status: Superseded (by ../tpt/docs/design/20261027_01_TPT_PLAN.md)`
    and its README Status cell
    `Superseded (by [<title>](../tpt/docs/design/20261027_01_TPT_PLAN.md))`,
    a reference outside the repository's root, relative to it"
  - "`~/src/rules` at `8ed8912`: `rules/CRITICAL_RULES.md`, the rules this
    tool reads by (Rules 0, 1, 3.6 and 4)"
  - "flankr's `docs/design/` at `35ab194` (34 plans): front-matter list
    items as plain or double-quoted scalars continued on lines indented
    further; `status: Retired (by 20261022_01_ORCHESTRATION_DAEMON_PLAN)`
    with a bare name; amendment headings
    `## Amendment — YYYY-MM-DD HH:MM TZ: subject`; living sections named in
    amendment subjects (\"(living section L3)\"); plans added after 20:00
    EDT dated by the local day, not the UTC day"
  - "`go version`: go1.26.1 darwin/arm64"
related:
  - docs/design/20261027_01_TPT_PLAN.md (the plan this one and plan 03
    split)
  - docs/design/20261027_03_TPT_TRANSACTIONS_PLAN.md (the write side;
    depends on this plan's parsing, naming, checks and JSON)
  - ~/src/rules/rules/CRITICAL_RULES.md (the canonical rules)
  - AGENTS.md (this project's rules text and Go gates)
  - "A later flankr plan: a configured-tools hook through which flankr's
    general agent may call `tpt ... --json`"
---

# tpt queries, listing, reading and checking planning documents without changing them

## 1. Goal

The owner's planning documents (Rules 0, 1 and 4) are kept by hand, by the
owner and by agents following the rules. The commonest need is reading
them: which plans are in implementation, what a plan decided, when it was
last amended, whether the README's table still matches. `tpt` answers
those questions and never changes a planning document:

- list the plans and specs of a project, filtered by status, kind, date or
  text, with their last amendment;
- show one, and print its exact amendment timestamps, and those of
  `CHANGES.md`, so they are copied rather than recalled;
- check a project's documents and `AGENTS.md` against the rules and report
  what does not match.

Writing (new plans, amendments, status changes, `CHANGES.md` entries) is
plan `20261027_03_TPT_TRANSACTIONS_PLAN`. Until that plan is implemented,
every write stays with the author, done by hand as the rules describe.
`tpt` knows nothing about any project's language, so it works the same in
every project.

## 2. Decisions

1. **One binary, `tpt`, with subcommands:** `tpt plans list|show|times`,
   `tpt changes list`, `tpt check`, `tpt check-agents`, `tpt install`,
   `tpt help [json]`, `tpt version`. Built with `go install ./cmd/tpt`.
   Plan 03 adds `tpt plans new|amend|status` and `tpt changes add` to the
   same binary.
2. **Read-only by construction.** No command in this plan opens a file
   inside the repository root for writing. The packages below read through
   `os.ReadFile` and `os.ReadDir` only; `internal/install` is the one
   package that writes, and only under `$HOME/.claude`. Step 2's test runs
   every command against a copy of a sample project and compares the
   tree's file names, sizes, modes and SHA-256 before and after.
3. **Go, standard library only.** `go.mod`: `module github.com/tmzt/tpt`,
   `go 1.26`. Layout:

   ```
   cmd/tpt/main.go            argument parsing, dispatch, help, exit codes
   internal/repo/             finding the repository root
   internal/clock/            the clock, the day, --time-offset
   internal/frontmatter/      the YAML subset parser (decision 5)
   internal/plan/             plan files: names, front matter, amendments,
                              status references
   internal/readme/           reading the Architectural decisions table
   internal/changes/          reading CHANGES.md entries
   internal/check/            tpt check and tpt check-agents
   internal/diff/             a line diff for check-agents and install
   internal/install/          tpt install
   skills/tpt/SKILL.md        the skill
   testdata/                  sample projects
   ```

   No YAML library: the front matter is a small fixed subset, and nothing
   in this plan rewrites it. No CLI framework: the subcommands fit
   `flag.FlagSet`. Flags may come before or after positional arguments;
   `--` ends flags.
4. **The repository root.** From the working directory (or `-C <dir>`),
   walk up to the first directory containing `.git` (a directory, or a file
   as in a worktree). `git` is not run. Paths used: `<root>/docs/design/`,
   `<root>/README.md`, `<root>/CHANGES.md`, `<root>/AGENTS.md`. No `.git`
   up to `/`: exit 4.
5. **Parsing a plan file.**
   - **File name:** `^(\d{8})_(\d{2})_([A-Z0-9]+(?:_[A-Z0-9]+)*)\.md$`:
     date, `NN`, name. A name ending in `_PLAN` is a plan, anything else a
     spec. Other `.md` files are reported by `check` as `BAD_FILENAME`;
     subfolders are not read.
   - **Front matter:** the first line is exactly `---`, ending at the next
     line that is exactly `---`.
   - **The YAML subset:** `key: value` at column 0 (`key` matching
     `[a-z_]+`); a value is a plain scalar, a double-quoted scalar (`\"` and
     `\\` escapes, may span lines), or empty followed by a list; list items
     start with `- ` at any indent above 0 and continue on lines indented
     more than their `-`, joined with single spaces; `key: []` is an empty
     list; `#` comment lines are skipped. Anything else is a parse error
     with its line number.
   - **Known keys:** `title`, `date`, `status`, `covers`, `sources`,
     `related` (a list or a scalar, kept as a list), and optional
     `living_sections`. Unknown keys are kept in `extra`.
   - **Amendments:** outside fenced code blocks (a line starting
     ```` ``` ```` or `~~~` toggles a fence), a line matching
     `^## Amendment — (\d{4}-\d{2}-\d{2} \d{2}:\d{2} <zone>): (.+)$`
     (`—` is U+2014), where `<zone>` is `[A-Z][A-Za-z0-9+-]{1,5}` or an
     offset `[+-]\d{2}(\d{2})?`. Its body runs to the next level-2 heading
     outside a fence. A subject ending in `(living section <X>)` names a
     living section.
   - **Living sections** are the `living_sections:` list together with
     every `<X>` named in amendment subjects.
   - **The body** (between the front matter and the first amendment) is
     read only for its level-2 headings and, with `--body`, printed.
6. **Status values and references** (Rule 1.3): `Draft`, `Hold`,
   `In implementation`, `Implemented`, `Superseded (by <ref>)`,
   `Retired (by <ref>)`. The JSON carries `status` (the full text),
   `status_base` (the word or words before ` (by`) and `status_by`.
   `<ref>` is resolved, in order, as:
   1. a Markdown link `[text](target)`: its target, then as below;
   2. a base name or file name: `docs/design/<ref>` (with `.md` added when
      missing);
   3. a path containing `/`: relative to the root. It may leave the root,
      as `../tpt/docs/design/20261027_01_TPT_PLAN.md` from `~/src/rules`
      does; such a reference is **external**.

   A reference that resolves to no existing file is `BAD_STATUS_REF` in
   `check`. An external file is checked for existence only and not parsed.
7. **Naming a plan (`<name>`),** tried in order: a file name or path; a
   base name; `YYYYMMDD_NN`; `NN` alone, meaning today's plan with that
   number (decision 8); a case-insensitive substring of the name part that
   matches exactly one file. No match, or more than one: exit 2, listing
   the candidates (for `NN` with no plan today, the newest plans with that
   number).
8. **Time.**
   - **Today** is the date in the local time zone, as the owner's plans
     are dated. `--time-offset <offset>` (a global flag; `UTC`, `+00:00`,
     `-04:00`, `+0530`), or the environment variable `TPT_TIME_OFFSET`
     when the flag is not given, uses that offset instead. It changes the
     zone only, never the instant; there is no way to set the clock.
     Today is used by `NN` alone and by `--since`/`--until`.
   - **Read** timestamps are ordered by mapping the zone to an offset: an
     explicit offset; the local zone's own abbreviations (found by
     formatting 1 January and 1 July of the timestamp's year); `UTC`,
     `GMT`, `EST`/`EDT`, `CST`/`CDT`, `MST`/`MDT`, `PST`/`PDT`. An unknown
     zone is `UNKNOWN_ZONE` (warning) and compares by its text.
9. **The commands.** Common flags: `-C <dir>`, `--time-offset`, `--json`.
   - `tpt plans list [--status S] [--kind plan|spec] [--since DATE]
     [--until DATE] [--match TEXT] [--living] [--json]`: plans and specs,
     oldest first (date, then `NN`). `--status` matches `status_base`
     case-insensitively and may be repeated; `--since` and `--until` take
     `YYYY-MM-DD`, `today` or `-<n>d` and compare the file name's date;
     `--match` is a case-insensitive substring of the name or title;
     `--living` keeps plans that have living sections. One line each:
     `20261027_05  Draft  <title>  (last amendment 2026-10-27 12:37 EDT)`.
   - `tpt plans show <name> [--body] [--json]`: the front matter, the
     body's level-2 headings, and each amendment's timestamp, subject and
     line. `--body` adds the full text.
   - `tpt plans times <name> [--json]`: the front-matter date, then one
     line per amendment: `<timestamp>  <line>  <subject>`.
   - `tpt changes list [--since DATE] [--match TEXT] [--json]`: the
     entries of `CHANGES.md`, each a line matching
     `^## (\d{4}-\d{2}-\d{2} \d{2}:\d{2} <zone>) — (.+)$` outside fences,
     one per line as `<timestamp>  <line>  <subject>`, with the plans its
     body links (`docs/design/*.md` targets) in `--json`.
   - `tpt check [--json]`: decision 10.
   - `tpt check-agents [--source PATH] [--diff] [--json]`: decision 11.
   - `tpt install [--source PATH] [--skill] [--dry-run]`: decision 13.
   - `tpt help json`: the JSON shapes of decision 12, as text.
   - `tpt version`: module version and VCS revision from
     `debug.ReadBuildInfo`.
10. **`tpt check`** reads and reports; it never changes a file. Exit 0 with
    no errors, 1 with any. Each problem has a code, a severity, a file, a
    line and a message:

    | Code | Severity | When |
    | --- | --- | --- |
    | `BAD_FILENAME` | error | a `.md` in `docs/design/` not matching decision 5 |
    | `FM_MISSING` | error | no front matter |
    | `FM_PARSE` | error | front matter outside the subset |
    | `FM_MISSING_KEY` | error | `title`, `date` or `status` missing |
    | `FM_MISSING_LIST` | warning | `covers`, `sources` or `related` missing |
    | `FM_DATE_MISMATCH` | error | front-matter date ≠ file name date |
    | `BAD_STATUS` | error | status not in decision 6 |
    | `BAD_STATUS_REF` | error | `(by <ref>)` resolves to no file |
    | `BAD_AMENDMENT_HEADING` | error | a `## Amendment` line not matching decision 5 |
    | `AMENDMENT_ORDER` | error | an amendment earlier than the one before (equal minutes are fine) |
    | `AMENDMENT_BEFORE_DATE` | error | an amendment before the plan's date |
    | `UNKNOWN_ZONE` | warning | a zone not in decision 8 |
    | `README_MISSING` | error | no `README.md` or no `## Architectural decisions` |
    | `README_NOT_LAST` | error | anything but blank lines after the table |
    | `README_MISSING_ROW` | error | a plan or spec with no row |
    | `README_EXTRA_ROW` | error | a row linking no file in `docs/design/` |
    | `README_ORDER` | error | rows not oldest first |
    | `README_TITLE` | error | link text ≠ front-matter title |
    | `README_DATE` | error | Date cell ≠ front-matter date |
    | `README_STATUS` | error | Status cell ≠ front-matter status, a `(by <ref>)` compared by the file each side resolves to (decision 6) |
    | `README_LINK` | error | a Document link that is absolute or a URL (Rule 4.2) |
    | `CHANGES_BAD_HEADING` | error | a `## ` line in `CHANGES.md` not matching decision 9 |
    | `CHANGES_ORDER` | error | `CHANGES.md` entries out of order |

    The README table is the lines after `## Architectural decisions`: a
    header row with exactly the cells `Document`, `Date`, `Status`,
    `Decision`, a delimiter row, then rows. Cells are split on `|` not
    preceded by `\`, and trimmed. A Status cell's `(by …)` may hold a
    relative link that leaves the root, as `~/src/rules`' README does;
    that is not `README_LINK`.
11. **`tpt check-agents`.** The source is `--source PATH`, else
    `~/src/rules/rules/CRITICAL_RULES.md` (the canonical copy), else
    `~/.claude/rules/CRITICAL_RULES.md`. `AGENTS.md` must start with the
    source's bytes, followed by `\n---\n\n# This project: `. Exit 0 when
    it does, 1 when not. On a mismatch it lists, for the title paragraph
    and each `## ` section of the source, whether `AGENTS.md` has it
    identical, different or missing; `--diff` adds a unified diff of each
    differing section, as an aid to moving a project onto the exact text.
12. **JSON.** Every `--json` output is one JSON object on stdout with
    `"schema": 1`, `snake_case` fields, `null` for absent values and never
    `null` for lists. The shapes are described here and printed by
    `tpt help json`; each command's `--help` names its shape. `schema` is
    bumped when a shape changes in a way that is not additive; plan 03's
    additions are additive. `tpt` is an application: no `VERSIONS.md`.
    - A plan (`show`; `list` items leave out `headings` and `body`):

      ```json
      {
        "file": "docs/design/20261027_05_PLANNING_FOLLOWUPS_PLAN.md",
        "base": "20261027_05_PLANNING_FOLLOWUPS_PLAN",
        "date_from_name": "2026-10-27",
        "nn": 5,
        "name": "PLANNING_FOLLOWUPS_PLAN",
        "kind": "plan",
        "title": "...",
        "date": "2026-10-27",
        "status": "Draft",
        "status_base": "Draft",
        "status_by": null,
        "covers": [], "sources": [], "related": [],
        "living_sections": [],
        "extra": {},
        "headings": [{"line": 58, "text": "1. Goal"}],
        "body": null,
        "amendments": [{"index": 1, "line": 190,
          "timestamp": "2026-10-27 12:33 EDT",
          "time": "2026-10-27T12:33:00-04:00",
          "subject": "...", "living_section": null, "body": null}],
        "last_amendment": "2026-10-27 12:37 EDT",
        "readme": {"row": 37, "status": "Draft", "decision": "..."},
        "error": null
      }
      ```

      `time` is RFC 3339, or `null` for an unknown zone. `status_by` is
      `{"ref": "...", "file": "...", "external": false, "exists": true}`
      or `null`; `file` is relative to the root (`../tpt/docs/design/...`
      when external). A file that can't be parsed is listed by `list` with
      `error` set.
    - `list`: `{"schema": 1, "root": "...", "today": "2026-10-27",
      "plans": [...]}`; `show`: `{"schema": 1, "plan": {...}}`; `times`:
      `{"schema": 1, "file", "date", "times": [{"index", "line",
      "timestamp", "subject"}]}`; `changes list`: `{"schema": 1,
      "entries": [{"line", "timestamp", "time", "subject", "plans":
      ["docs/design/..."]}]}`.
    - `check`, `check-agents`: `{"schema": 1, "ok", "errors", "warnings",
      "problems": [{"code", "severity", "file", "line", "message"}],
      "sections": [{"heading", "state", "diff"}]}`, `sections` only for
      `check-agents`.
    - Errors: `{"schema": 1, "error": {"code", "message", "candidates":
      []}}` on stdout with the exit code below; without `--json`, on
      stderr.
13. **`tpt install`.** Makes `~/.claude/rules/CRITICAL_RULES.md` a symlink
    to the canonical copy (`--source`, default
    `~/src/rules/rules/CRITICAL_RULES.md`, which must exist). Already that
    symlink: exit 0. A regular file identical to the source: renamed to
    `CRITICAL_RULES.md.pre-install`, then linked. A file that differs: exit
    1 with the diff, nothing changed. `--skill` does the same for
    `~/.claude/skills/tpt` → `<this repository>/skills/tpt` (run from this
    repository). `--dry-run` prints what it would do.
14. **Exit codes.** 0 success (for checks, no errors); 1 checks found
    errors, or a refused install; 2 usage, no match or ambiguous `<name>`;
    3 a document could not be parsed; 4 environment (no work tree, a file
    not readable). Plan 03 adds its own refusals under 1 and a code 5.
15. **The skill.** `skills/tpt/SKILL.md` tells agents to use
    `tpt plans list`/`show` to find plans, `tpt plans times` and
    `tpt changes list` to cite timestamps, and `tpt check` after editing a
    planning document; and that new plans, amendments, status changes and
    `CHANGES.md` entries are made by hand, as the rules say, after the
    owner agrees (Rule 2). Plan 03 extends it.

## 3. Steps

Before step 1, an entry in `CHANGES.md` names this plan. Step 1's commit
sets `status: In implementation`, appends the amendment saying
implementation has started and the document is immutable, and updates the
README row's Status cell. Each step is one commit passing the gates in
`AGENTS.md`.

1. **Module, root, clock, dispatch.** `go.mod`, `cmd/tpt` (dispatch, flag
   splitting, `--help`, exit codes, JSON errors), `internal/repo`,
   `internal/clock` with `--time-offset` and `TPT_TIME_OFFSET`,
   `tpt version`.
   **Done when:** `go install ./cmd/tpt` works and `tpt version` prints;
   tests show the root found from a nested folder and from a worktree
   whose `.git` is a file, exit 4 outside a work tree, exit 2 for an
   unknown command, and today computed in the local zone and under
   `--time-offset UTC` across a local evening that is the next UTC day.
2. **Reading plans.** `internal/frontmatter`, `internal/plan` (with status
   references, decision 6), `internal/readme`, `tpt plans list` (all
   filters), `show`, `times`, `tpt help json`.
   **Done when:** against a copy of flankr's `docs/design/` and README in
   `testdata/flankr/` (copied at a named commit), every plan parses;
   statuses and amendment counts match `grep`'s; `times` prints the same
   headings as `grep '^## Amendment'`; each filter selects what `grep`
   selects; the ways of naming a plan resolve, an ambiguous one exits 2
   with candidates; malformed front matter exits 3 with its line; a copy
   of `~/src/rules`' `docs/design/` and README in `testdata/rules/` beside
   a `testdata/tpt/` copy shows plan 01's `status_by` as external and
   existing; golden files fix the `--json` output of `list`, `show` and
   `times`; and the tree comparison of decision 2 shows nothing changed.
3. **`tpt check` and `tpt changes list`.** `internal/changes`,
   `internal/check`, the codes of decision 10.
   **Done when:** `tpt check` passes on this repository, on
   `testdata/flankr/` and on `testdata/rules/` (or its findings are listed
   in this plan's implementation amendment and confirmed by hand as real);
   each code in decision 10 is produced by its own fixture; `changes list`
   on this repository prints the same headings as `grep '^## ' CHANGES.md`;
   and the `--json` outputs have golden files.
4. **`tpt check-agents`.** `internal/diff`.
   **Done when:** this repository's `AGENTS.md` and `~/src/rules`'
   `AGENTS.md` pass; a fixture with a changed section, and one with a
   missing section, report that section, with a correct `--diff`.
5. **`tpt install`.**
   **Done when:** tests in a temporary `$HOME` cover the symlink already
   there, an identical file renamed and linked, and a differing file
   refused with its diff; then, on the owner's go-ahead, it is run on this
   machine, `cmp ~/.claude/rules/CRITICAL_RULES.md
   ~/src/rules/rules/CRITICAL_RULES.md` is silent, and a new Claude Code
   session still shows the rules.
6. **The skill.** `skills/tpt/SKILL.md` and `tpt install --skill`.
   **Done when:** a Claude Code session in flankr lists the skill, and an
   agent asked which plans are in implementation answers from
   `tpt plans list --status "in implementation"`.

Steps 1 and 2 come first; 3 and 4 need 2; 5 and 6 come last.

## 4. Open questions for the owner

1. **The GitHub repository.** `github.com/tmzt/tpt` is assumed; it is
   created and pushed by the owner, or on the owner's go-ahead.
2. **`tpt check` by hand only, or also in a git hook?** This plan runs it
   by hand and from the skill; a pre-commit hook would be a later plan.
3. **External references.** Decision 6 accepts a `(by <ref>)` path that
   leaves the root, as `~/src/rules` wrote for tpt's plan 01, and checks
   only that the file exists. Should Rule 1.3 instead say how a plan in
   another repository is named (for example `tpt:20261027_01_TPT_PLAN`),
   so it does not depend on the two checkouts sitting side by side?

## Amendment — 2026-10-28 19:42 EDT: `-C <dir>` works as it does in git

On the owner's instruction (2026-10-28): "use -C in tpt like it works in
git". This replaces `-C <dir>` as one of the common flags in decision 9,
and "From the working directory (or `-C <dir>`)" in decision 4.

- `-C <dir>` is a global option, given before the subcommand, as in
  `tpt -C ~/src/rules plans list` (git: `git -C <dir> log`). After the
  subcommand it is a usage error (exit 2) naming the right place.
- `tpt` behaves as if started in `<dir>`: it changes into it before doing
  anything else, so the root is found from there (decision 4) and every
  relative path among the later arguments (a `<name>` given as a path,
  `--source`) is taken relative to it.
- It may be repeated; each non-absolute `<dir>` is relative to the one
  before (`tpt -C ~/src -C rules check` is `tpt -C ~/src/rules check`).
  `-C ""` leaves the directory unchanged. A `<dir>` that does not exist
  or is not a directory exits 4.
- `--time-offset` and `--json` stay as decision 9 has them.

Step 1 is extended: its **Done when:** also holds when tests show a
repeated, relative `-C` composing as above, `-C ""` doing nothing, and
`-C` after the subcommand exiting 2.

## Amendment — 2026-10-28 19:47 EDT: status: In implementation; implementation started, the document is now immutable

Approved by the owner on 2026-10-28 ("approve and implement query side
only"). Step 1 is implemented in the commit that adds this amendment. From
here this document changes only on the owner's explicit instruction
(Rule 1.5); departures are recorded in `CHANGES.md` (Rule 1.7).
