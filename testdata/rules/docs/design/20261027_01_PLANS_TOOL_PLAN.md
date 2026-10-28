---
title: The rules tool, a Go CLI for reading and modifying planning documents
date: 2026-10-27
status: Superseded (by ../tpt/docs/design/20261027_01_TPT_PLAN.md)
covers:
  - "`rules`, a Go command-line tool, standard library only, run from any
    directory inside a project's git work tree"
  - "Reading plans and specs in `docs/design/` (Rule 1): `rules plans list`,
    `rules plans show`, `rules plans times`"
  - "Modifying them only as the rules allow: `rules plans new`,
    `rules plans amend`, `rules plans status`; `CHANGES.md` entries with
    `rules changes list` and `rules changes add`"
  - "Consistency checks: `rules check` (README table, naming, status values,
    timestamps) and `rules check-agents` (a project's `AGENTS.md` against
    `rules/CRITICAL_RULES.md`)"
  - "`--json` output for programs, with fixed shapes and exit codes"
  - "`rules install`: `~/.claude/rules/CRITICAL_RULES.md` as a symlink to
    this repository's copy"
  - "A Claude Code skill, `skills/plans/SKILL.md`, as the last step"
  - "Not covered: flankr calling the tool (a configured-tools hook, flankr's
    own later plan); `VERSIONS.md` and tags for this tool (open question 6);
    running `git commit` for the user; editing any document's body"
sources:
  - "Owner (2026-10-27), in flankr's planning discussion: \"interacting with
    my planning system should be via a skill or addon, maybe via a small
    cli?\"; \"I'm thinking about creating ~/src/rules which would take over
    for the shared memory and could also have that tool\""
  - "flankr plan `docs/design/20261027_05_PLANNING_FOLLOWUPS_PLAN.md`, its
    12:35 EDT amendment: `list_plans` dropped from flankr; the planning
    system's tooling is a CLI and a skill in `~/src/rules`; a
    configured-tools hook is left to a later flankr plan"
  - "`rules/CRITICAL_RULES.md` at `e3f744c` (a copy of
    `~/.claude/rules/CRITICAL_RULES.md`, 11990 bytes): Rules 0, 1, 3.6 and 4
    define the documents this tool reads and writes"
  - "flankr's `docs/design/` as of `35ab194` (35 plans), the conventions in
    use: front-matter list items as plain or double-quoted scalars that
    continue on lines indented further; `status: Retired (by
    20261022_01_ORCHESTRATION_DAEMON_PLAN)` with a bare name, while the
    README's Status cell links it; amendment headings
    `## Amendment — YYYY-MM-DD HH:MM TZ: subject`, two with the same minute;
    living sections named in an amendment's body and subject (\"(living
    section L3)\"), not in the front matter"
  - "`go version`: go1.26.1 darwin/arm64"
related:
  - rules/CRITICAL_RULES.md (the rules the tool enforces)
  - AGENTS.md (this project's rules text and Go gates)
  - /Users/tmeade/src/flankr/docs/design/20261027_05_PLANNING_FOLLOWUPS_PLAN.md (why the tool lives here and not in flankr)
  - "A later flankr plan: a configured-tools hook through which flankr's
    general agent may call `rules ... --json` (depends on this plan's JSON
    shapes)"
---

# The rules tool, a Go CLI for reading and modifying planning documents

## 1. Goal

The owner's planning system (Rules 0, 1 and 4) is kept by hand today: agents
write front matter, amendment headings, timestamps and README rows
themselves, and cite amendment times from memory. A small CLI makes the
mechanical parts exact:

- reading: list the plans with their statuses, show one, and print its exact
  timestamps so they are copied rather than recalled;
- writing: create a plan, append an amendment, change a status, append a
  `CHANGES.md` entry, each stamped from the system clock and each touching
  only what the rules allow;
- checking: the README's decision table against the plans, names, status
  values, timestamp order, and `AGENTS.md` against the shared rules.

It knows the owner's conventions and nothing about any project's language,
so it works the same in flankr (Rust), this repository (Go) or any other
project.

## 2. Decisions

1. **Name and shape: one binary, `rules`, with subcommand groups.**
   - `rules plans list|show|times|new|amend|status`,
     `rules changes list|add`, `rules check`, `rules check-agents`,
     `rules install`, `rules version`.
   - Why `rules`: the repository is the rules' home, and the tool's job is
     enforcing them; the plans are one group of documents among several
     (`CHANGES.md`, `AGENTS.md`, the README table). Alternatives are open
     question 1.
   - Built with `go install ./cmd/rules` into `$GOBIN` (or `~/go/bin`).
2. **Go, standard library only.**
   - `go.mod`: `module github.com/tmzt/rules`, `go 1.26` (from `go version`,
     go1.26.1). The module path is open question 2.
   - Layout:

     ```
     cmd/rules/main.go          argument parsing, dispatch, exit codes
     internal/repo/             finding the repository root
     internal/clock/            the system clock and timestamp format
     internal/frontmatter/      the YAML subset parser (decision 4)
     internal/plan/             plan files: names, front matter, amendments
     internal/readme/           the Architectural decisions table
     internal/changes/          CHANGES.md entries
     internal/check/            rules check and rules check-agents
     internal/diff/             a line diff for check-agents (Myers, ~150 lines)
     internal/editor/           body from stdin or $VISUAL/$EDITOR
     internal/install/          rules install
     testdata/                  sample projects (decision 12)
     ```
   - No dependency is needed. The two candidates and why not: a YAML
     library (`gopkg.in/yaml.v3`) — the front matter is a small fixed subset
     and the tool never re-serialises it (only the `status:` line is ever
     rewritten, decision 8), so a full YAML parser buys nothing and would
     reformat nothing anyway; a CLI framework (`cobra`) — about a dozen
     subcommands fit `flag.FlagSet`. Diffing (for `check-agents`) is a small
     Myers implementation in `internal/diff`.
   - Flags may come before or after positional arguments
     (`rules plans show 05 --json`): each subcommand's arguments are split
     into flags and positionals before `FlagSet.Parse`, and `--` ends flags.
3. **The repository root.**
   - From the working directory (or `-C <dir>`, a global flag), walk up to
     the first directory containing `.git` (a directory, or a file as in a
     worktree or submodule). That directory is the root. The `git` binary is
     not run.
   - Paths used: `<root>/docs/design/`, `<root>/README.md`,
     `<root>/CHANGES.md`, `<root>/AGENTS.md`.
   - No `.git` found up to `/`: exit 4, "not inside a git work tree".
4. **Parsing a plan file.**
   - **File name:** `^(\d{8})_(\d{2})_([A-Z0-9]+(?:_[A-Z0-9]+)*)\.md$`.
     Group 1 is the date, group 2 `NN`, group 3 the name. A name ending in
     `_PLAN` is a plan (`kind: "plan"`), anything else a spec
     (`kind: "spec"`). Other `.md` files in `docs/design/` are listed by
     `rules check` as `BAD_FILENAME` and otherwise ignored. Subfolders are
     not read.
   - **Front matter:** the file's first line is exactly `---`; it ends at
     the next line that is exactly `---`. Without both, exit 3 for `show`,
     and `FM_MISSING` from `check`; `list` shows the file with
     `"error"` set.
   - **The YAML subset** (all that the owner's plans use):
     - `key: value` at column 0, `key` matching `[a-z_]+`;
     - a value is a plain scalar (rest of line, trimmed), a double-quoted
       scalar (`"..."` with `\"` and `\\` escapes, may span lines), or empty
       followed by a list;
     - a list is lines starting `  - ` (any indent > 0, then `- `); an item
       continues on following lines indented more than its `-`; continuation
       lines are joined with single spaces;
     - `key: []` is an empty list; `#` comments on their own line are
       skipped;
     - anything else (mappings inside lists, anchors, `|` and `>` blocks) is
       a parse error with its line number, exit 3.
   - **Known keys:** `title`, `date` (`YYYY-MM-DD`), `status` (decision 5),
     `covers`, `sources`, `related` (each a list or a scalar, kept as a
     list), and optional `living_sections` (a list of section names, Rule
     1.6). Unknown keys are kept in `extra` as strings or lists.
   - **Amendments:** outside fenced code blocks (lines starting ```` ``` ````
     or `~~~` toggle a fence), a line matching

     ```
     ^## Amendment — (\d{4}-\d{2}-\d{2} \d{2}:\d{2} [A-Z][A-Za-z0-9+-]{1,5}): (.+)$
     ```

     (`—` is U+2014) starts an amendment. Its body runs to the next level-2
     heading (`## `) outside a fence, or the end of the file. A subject
     ending in `(living section <X>)` sets the amendment's `living_section`
     to `<X>`. A line starting `## Amendment` that does not match (a hyphen
     or en dash, a missing zone, seconds) is `BAD_AMENDMENT_HEADING` in
     `check` and is not counted.
   - **The body** is everything between the front matter and the first
     amendment. The tool reads it only to report its size and level-2
     headings in `show`; it never writes it.
5. **Status values.** Exactly one of:

   | Status | Front-matter form |
   | --- | --- |
   | `Draft` | `Draft` |
   | `Hold` | `Hold` |
   | `In implementation` | `In implementation` |
   | `Implemented` | `Implemented` |
   | `Superseded` | `Superseded (by <ref>)` |
   | `Retired` | `Retired (by <ref>)` |

   `<ref>` is a plan's base name (`20261022_01_ORCHESTRATION_DAEMON_PLAN`,
   as flankr writes it), its file name, or a Markdown link to it; each is
   accepted, and `check` reports a `<ref>` that names no file in
   `docs/design/` as `BAD_STATUS_REF`. The JSON carries `status` (the full
   text) and `status_base` (the first column). Anything else is
   `BAD_STATUS`. The tool writes the base-name form in front matter and the
   link form in the README, as flankr does.
6. **Naming a plan on the command line (`<name>`).** Tried in order:
   1. an exact file name or a path to it (`docs/design/X.md`, `X.md`);
   2. a base name without `.md`;
   3. `YYYYMMDD_NN`;
   4. `NN` alone (two digits): **today's** plan with that number, today
      from the system clock — the way plans are spoken of on the day
      ("plan 05");
   5. a case-insensitive substring of the name part (`PLANNING_FOLLOWUPS`,
      `followups`) that matches exactly one file.

   No match: exit 2, "no plan matches". More than one at step 5: exit 2,
   listing the candidates. A modifying command prints the resolved file
   name on stderr before writing.
7. **Timestamps.**
   - Written as Go's `time.Now().Format("2006-01-02 15:04 MST")`, the same
     text as `date "+%Y-%m-%d %H:%M %Z"`, in the local zone. The clock is an
     interface in `internal/clock`, replaced only by tests; there is no flag
     or environment variable that sets the time, so a timestamp can't be
     typed by hand through the tool.
   - Read for ordering by mapping the zone abbreviation to an offset: the
     local zone's own abbreviations (standard and daylight, found by
     formatting 1 January and 1 July of the timestamp's year), then
     `UTC`, `GMT`, `EST`/`EDT`, `CST`/`CDT`, `MST`/`MDT`, `PST`/`PDT`. An
     unknown zone is `UNKNOWN_ZONE` (warning) and compares by its written
     text.
   - Order rules (`check`): a plan's amendments are non-decreasing in time
     (equal minutes are fine); none is before the front-matter `date`
     (compared by day); the front-matter `date` equals the file name's
     date; `CHANGES.md` entries are non-decreasing.
   - Writing refuses (exit 1, `CLOCK_BEHIND`) when the new timestamp would
     be earlier than the file's last one, so a wrong clock is caught rather
     than recorded.
8. **What each modifying command may change.** Every write is checked
   before it is made:
   - an append (`amend`, `changes add`): the new content must start with
     the old content byte for byte;
   - `status`: the new content must equal the old with only the one
     `status:` line inside the front matter replaced, plus an appended
     amendment;
   - `new`: the file must not exist (opened with `O_EXCL`).
   - The README: only one row is appended (`new`) or only the Status cell
     (and, with `--decision`, the Decision cell) of one row is replaced
     (`status`).

   Files are written to a temporary file in the same folder and renamed
   over the original, keeping its mode. When a command writes two files
   (a plan and the README), both new contents are prepared and checked
   first, then the plan is written, then the README; if the README write
   fails, the plan's old content is restored and the command exits 4.
   The tool never runs `git`; committing stays with the author (Rule 3.3).
9. **The commands.** Common flags: `-C <dir>`, `--json`.
   - `rules plans list [--status S] [--kind plan|spec] [--json]`: every
     plan and spec, oldest first (date, then `NN`). `--status` matches
     `status_base` case-insensitively (`--status "in implementation"`).
     Text output, one per line:
     `20261027_05  Draft  The general agent's planning, …  (last amendment 2026-10-27 12:37 EDT)`.
   - `rules plans show <name> [--json]`: the front matter, the body's
     level-2 headings, and every amendment's timestamp, subject and line
     number. `--body` adds the full text of the body and amendments.
   - `rules plans times <name> [--json]`: the front-matter date, then one
     line per amendment: `<timestamp>  <line>  <subject>`. For citing times
     exactly. `rules changes list` does the same for `CHANGES.md`.
   - `rules plans new <title> [--spec] [--decision TEXT] [--json]`:
     - the name part is the title upper-cased, every run of characters
       other than `A-Z0-9` replaced by one `_`, trimmed of `_`, cut to 48
       characters at a `_`, then `_PLAN` appended unless `--spec` (and not
       doubled when the title already ends in "plan"); `--name NAME`
       overrides it;
     - `NN` is one more than the highest `NN` among today's files, `01` if
       none;
     - the file gets this front matter and skeleton:

       ```
       ---
       title: <title>
       date: <today>
       status: Draft
       covers: []
       sources: []
       related: []
       ---

       # <title>

       ## 1. Goal

       ## 2. Decisions

       ## 3. Steps

       ## 4. Open questions for the owner
       ```
     - the README gets a row
       `| [<title>](docs/design/<file>) | <today> | Draft | <decision> |`
       appended to the table; `--decision` is required (Rule 4.2's one
       line), and a `|` in it is written as `\|`.
     - It prints the new file's path. Filling the body is the author's
       work, in their editor, before the first commit; until then the plan
       is a new file and Rule 1.4 does not yet apply.
   - `rules plans amend <name> <subject> [--json]`: appends
     `\n## Amendment — <now>: <subject>\n\n<body>\n`, with exactly one blank
     line between the old last line and the heading. The body is read from
     stdin when stdin is not a terminal, otherwise from `$VISUAL`, then
     `$EDITOR`, then `vi`, on a temporary file; an empty body (only
     whitespace) cancels with exit 1 and nothing written. On a plan whose
     status is `In implementation`, `Implemented` or `Retired`, `amend`
     requires `--owner-instructed` (Rule 1.5: such plans change only on the
     owner's explicit instruction) unless the subject names a living
     section listed in `living_sections` (Rule 1.6).
   - `rules plans status <name> <status> [--by <name>] [--subject S]
     [--decision TEXT] [--json]`: in one run, replaces the front-matter
     `status:` line, appends the status-change amendment (body from stdin
     or the editor, as for `amend`), and replaces the README row's Status
     cell (and Decision cell with `--decision`). `<status>` is one of the
     base statuses; `Superseded` and `Retired` require `--by`, resolved as
     in decision 6. Allowed changes:

     | From | To |
     | --- | --- |
     | `Draft` | `Hold`, `In implementation`, `Superseded` |
     | `Hold` | `Draft` |
     | `In implementation` | `Implemented`, `Retired` |
     | `Implemented` | `Retired` |

     Anything else exits 1 (`BAD_TRANSITION`). The default subject is
     `status: <new status>` followed by, for `In implementation`,
     "; implementation started, the document is now immutable" (Rule 1.5);
     `--subject` replaces it. For `Implemented` and `Retired`, the body
     must contain at least one commit hash (`\b[0-9a-f]{7,40}\b`), as Rule
     1.3 asks them to list or name commits; otherwise exit 1.
   - `rules changes list [--json]`: entries of `CHANGES.md`, each a line
     matching `^## (\d{4}-\d{2}-\d{2} \d{2}:\d{2} \S+) — (.+)$` outside
     fences, with its timestamp, subject, line and the plans it links
     (`docs/design/*.md` links in its body).
   - `rules changes add <subject> --plan <name> [--plan <name>…] [--json]`:
     appends `\n## <now> — <subject>\n\nPlan: [<title>](docs/design/<file>)…\n\n<body>\n`
     (the plans comma-separated), body as for `amend`. `--plan` is required
     (Rule 0.2: an entry names its plan); `--plan none` writes no plan line,
     for entries such as adopting the rules. An empty `CHANGES.md` gets the
     entry with no leading blank line.
   - `rules check [--json]`: decision 10. Exit 0 with no errors, 1 with any.
   - `rules check-agents [--source PATH] [--diff] [--json]`: decision 11.
   - `rules install [--dry-run] [--skill]`: decisions 14 and 15.
   - `rules version`: the module version and VCS revision from
     `debug.ReadBuildInfo`.
10. **`rules check`.** Each problem has a code, a severity, a file, a line
    and a message:

    | Code | Severity | When |
    | --- | --- | --- |
    | `BAD_FILENAME` | error | a `.md` in `docs/design/` not matching decision 4 |
    | `FM_MISSING` | error | no front matter |
    | `FM_PARSE` | error | front matter outside the subset |
    | `FM_MISSING_KEY` | error | `title`, `date` or `status` missing |
    | `FM_MISSING_LIST` | warning | `covers`, `sources` or `related` missing |
    | `FM_DATE_MISMATCH` | error | front-matter date ≠ file name date |
    | `BAD_STATUS` | error | status not in decision 5 |
    | `BAD_STATUS_REF` | error | `(by <ref>)` names no file |
    | `BAD_AMENDMENT_HEADING` | error | a `## Amendment` line not matching |
    | `AMENDMENT_ORDER` | error | an amendment earlier than the one before |
    | `AMENDMENT_BEFORE_DATE` | error | an amendment before the plan's date |
    | `UNKNOWN_ZONE` | warning | a zone abbreviation not in decision 7 |
    | `STATUS_NO_AMENDMENT` | warning | status not `Draft` and no amendment subject or body mentions it |
    | `README_MISSING` | error | no `README.md` or no `## Architectural decisions` |
    | `README_NOT_LAST` | error | anything but blank lines after the table |
    | `README_MISSING_ROW` | error | a plan or spec with no row |
    | `README_EXTRA_ROW` | error | a row linking no file |
    | `README_ORDER` | error | rows not oldest first |
    | `README_TITLE` | error | link text ≠ front-matter title |
    | `README_DATE` | error | Date cell ≠ front-matter date |
    | `README_STATUS` | error | Status cell ≠ front-matter status (a `(by <ref>)` compared by the file it resolves to) |
    | `README_LINK` | error | a link that is absolute or a URL (Rule 4.2) |
    | `CHANGES_ORDER` | error | `CHANGES.md` entries out of order |
    | `CHANGES_BAD_HEADING` | error | a `## ` line in `CHANGES.md` not matching |

    The README table is the lines after `## Architectural decisions`: a
    header row with exactly the cells `Document`, `Date`, `Status`,
    `Decision`, a delimiter row, then rows. Cells are split on `|` not
    preceded by `\`, and trimmed.
11. **`rules check-agents`.**
    - The source is `--source PATH`, else `<root>/rules/CRITICAL_RULES.md`
      when the current repository is this one (it has that file), else
      `~/.claude/rules/CRITICAL_RULES.md` (after `rules install`, a symlink
      to this repository's copy).
    - **Exact mode** (the default): `AGENTS.md` must start with the
      source's bytes. This project's `AGENTS.md` is kept that way.
    - Otherwise it reports, section by section (the title paragraph, then
      each `## ` heading of the source), whether the section is present in
      `AGENTS.md` under the same heading and identical. `--diff` adds a
      unified diff for each differing section. Projects that adjusted the
      text (flankr's Rule 3.4 names `cargo`; its title is the project's)
      show those sections as differing; whether that is allowed, and how a
      project marks its adjustments, is open question 4.
    - Exit 0 when identical, 1 when any section differs or is missing.
12. **JSON.** Every `--json` output is one JSON object on stdout, with
    `"schema": 1`. Field names are `snake_case`; absent values are `null`,
    and lists are never `null`.

    A plan (`show`, and each item of `list` without `body`, `headings` and
    `amendments[].body`):

    ```json
    {
      "schema": 1,
      "file": "docs/design/20261027_05_PLANNING_FOLLOWUPS_PLAN.md",
      "base": "20261027_05_PLANNING_FOLLOWUPS_PLAN",
      "date_from_name": "2026-10-27",
      "nn": 5,
      "name": "PLANNING_FOLLOWUPS_PLAN",
      "kind": "plan",
      "title": "The general agent's planning, continued, and one file watcher for the daemon",
      "date": "2026-10-27",
      "status": "Draft",
      "status_base": "Draft",
      "status_by": null,
      "covers": ["..."],
      "sources": ["..."],
      "related": ["..."],
      "living_sections": [],
      "extra": {},
      "headings": [{"line": 58, "text": "1. Goal"}],
      "body": null,
      "amendments": [
        {
          "index": 1,
          "line": 190,
          "timestamp": "2026-10-27 12:33 EDT",
          "time": "2026-10-27T12:33:00-04:00",
          "subject": "a descriptive prefix with a rule line; ...",
          "living_section": null,
          "body": null
        }
      ],
      "last_amendment": "2026-10-27 12:37 EDT",
      "readme": {"row": 37, "status": "Draft", "decision": "..."},
      "error": null
    }
    ```

    `time` is RFC 3339 when the zone is known, else `null`. `status_by` is
    `{"ref": "...", "file": "docs/design/..."}` for `Superseded`/`Retired`.

    - `list`: `{"schema": 1, "root": "/abs/path", "plans": [<plan>…]}`.
    - `times`: `{"schema": 1, "file": "...", "date": "...", "times":
      [{"index", "line", "timestamp", "subject"}]}`.
    - `changes list`: `{"schema": 1, "entries": [{"line", "timestamp",
      "time", "subject", "plans": ["docs/design/..."]}]}`.
    - Modifying commands: `{"schema": 1, "written": ["docs/design/...",
      "README.md"], "timestamp": "2026-10-27 12:40 EDT", "plan": <plan>}`
      (`plan` absent for `changes add`, which returns `"entry"`).
    - `check` and `check-agents`: `{"schema": 1, "ok": false, "errors": 2,
      "warnings": 1, "problems": [{"code", "severity", "file", "line",
      "message"}], "sections": [{"heading", "state":
      "same|differs|missing", "diff"}]}` (`sections` for `check-agents`
      only).
    - Errors, with `--json`: `{"schema": 1, "error": {"code":
      "NO_MATCH", "message": "...", "candidates": []}}` on stdout, with the
      exit code below. Without `--json`, errors go to stderr.
13. **Exit codes.**

    | Code | Meaning |
    | --- | --- |
    | 0 | success; for `check`/`check-agents`, no errors |
    | 1 | refused by the rules (`BAD_TRANSITION`, `CLOCK_BEHIND`, frozen without `--owner-instructed`, empty body) or checks found errors |
    | 2 | usage: unknown command or flag, missing argument, no match or ambiguous `<name>` |
    | 3 | a document could not be parsed (front matter, README table) |
    | 4 | environment: not in a git work tree, a file not readable or writable, the editor failed |
14. **`rules install`.** Makes `~/.claude/rules/CRITICAL_RULES.md` a
    symlink to `<this repository>/rules/CRITICAL_RULES.md` (the repository
    found from the working directory, which must contain
    `rules/CRITICAL_RULES.md` and `cmd/rules`).
    - Already that symlink: nothing to do, exit 0.
    - A regular file identical to the source: renamed to
      `CRITICAL_RULES.md.pre-install`, then the symlink is made.
    - A regular file that differs: exit 1, printing the diff; nothing
      changes (the differences are merged into this repository first, by
      hand).
    - `--dry-run` prints what it would do.
15. **The skill.** `skills/plans/SKILL.md` tells Claude Code agents to use
    `rules plans …`, `rules changes add` and `rules check` instead of
    writing headings, timestamps and README rows by hand, and to cite times
    from `rules plans times`. It is installed by `rules install --skill`,
    which symlinks `~/.claude/skills/plans` to `<repo>/skills/plans`, with
    the same rules as decision 14 for an existing target.

## 3. Steps

Each step is one commit of the Go module, passing the gates in `AGENTS.md`
(`gofmt -l .` empty, `go vet ./...`, `go test ./...`).

1. **Module, root finding, clock, dispatch.** `go.mod`, `cmd/rules`
   (subcommand dispatch, flag splitting, exit codes, JSON error output),
   `internal/repo`, `internal/clock`, `rules version`.
   **Done when:** `go install ./cmd/rules` works; `rules version` prints;
   tests show the root found from a nested folder, from a worktree whose
   `.git` is a file, and exit 4 outside a work tree; an unknown command
   exits 2; the clock formats as `date "+%Y-%m-%d %H:%M %Z"` does
   (compared in a test that runs `date` when present).
2. **Reading plans.** `internal/frontmatter`, `internal/plan`,
   `internal/readme` (reading), `rules plans list`, `show`, `times`, with
   `--json`.
   **Done when:** run against a copy of flankr's `docs/design/` and
   `README.md` in `testdata/flankr/` (copied at a named commit), every plan
   parses, statuses and amendment counts match `grep`'s, `times` prints the
   same headings as `grep '^## Amendment'`, the five ways of naming a plan
   resolve (and an ambiguous substring exits 2 with candidates), and
   malformed front matter in a fixture exits 3 with its line.
3. **`rules check`.** `internal/check`, the codes of decision 10, and
   `rules changes list`.
   **Done when:** `rules check` on this repository and on
   `testdata/flankr/` exits 0 (or its findings are listed in this plan's
   implementation amendment and confirmed by hand as real), and one
   fixture per code produces exactly that code.
4. **Writing: `amend` and `changes add`.** `internal/editor`, the append
   check of decision 8, the frozen-plan guard, `CLOCK_BEHIND`.
   **Done when:** tests on a temporary copy show an amendment appended with
   one blank line before it and the file's old bytes unchanged; body from a
   pipe and from a fake `$EDITOR` script; an empty body writing nothing; a
   frozen plan refused without `--owner-instructed` and allowed for a
   listed living section; a clock earlier than the last amendment refused;
   `changes add` requiring `--plan`.
5. **Writing: `new` and `status`.** README row append and Status cell
   replace, the transition table, the two-file write with restore.
   **Done when:** tests show `new` choosing the next `NN` for today and the
   README row it appends; `status` changing only the `status:` line,
   appending the amendment and changing only the row's Status cell; every
   disallowed transition refused; `Superseded`/`Retired` requiring `--by`
   and writing the base name in front matter and the link in the README;
   `Implemented` refused without a commit hash; a README that can't be
   written leaving the plan as it was; and `rules check` passing after each.
6. **`rules check-agents`.** `internal/diff`, exact and section modes.
   **Done when:** this repository's `AGENTS.md` passes in exact mode; a
   fixture copy of flankr's `AGENTS.md` lists the title and Rule 0, 1.7,
   3.1, 3.4 sections (and any others that differ) with correct diffs; a
   missing section is reported as missing.
7. **`rules install`.** Decision 14, with `--dry-run`.
   **Done when:** tests in a temporary `$HOME` cover the symlink already
   present, an identical file renamed and replaced, and a differing file
   refused with its diff; then, on the owner's go-ahead, run for real on
   this machine, `cmp ~/.claude/rules/CRITICAL_RULES.md
   rules/CRITICAL_RULES.md` is silent, and a new Claude Code session still
   shows the rules loaded from `~/.claude/CLAUDE.md`.
8. **The skill.** `skills/plans/SKILL.md` and `rules install --skill`
   (decision 15).
   **Done when:** after installing, a Claude Code session in flankr lists
   the `plans` skill, and an agent asked to amend a plan uses
   `rules plans amend` and the result passes `rules check`.

Steps 1 to 3 are read-only and come first; 4 and 5 need 2; 6 needs 1;
7 and 8 come last.

## 4. Open questions for the owner

1. **The name.** `rules` with `plans`/`changes`/`check` groups, as
   proposed; or `plans` alone (shorter for the common case, but
   `plans check-agents` reads oddly); or `tmrules`/`planr` to avoid a
   generic word on `PATH`? `rules` is not taken on this machine today
   (to be checked with `command -v rules` in step 1).
2. **The module path.** `github.com/tmzt/rules`, matching a GitHub
   repository that doesn't exist yet, or a local path such as `rules`
   until a remote is made?
3. **`NN` alone means today's plan** (decision 6, step 4). Or the newest
   plan with that `NN` on any day?
4. **Adjusted rules text in other projects.** This project's `AGENTS.md`
   is byte-identical to the source; flankr's is adjusted (its title, "this
   file" for `CHANGES.md`, `cargo` in Rule 3.4). Should every project move
   to the identical text plus its own section (as here), so that
   `check-agents` can require an exact match everywhere; or should
   adjustments stay, with `check-agents` reporting them as differences to
   review?
5. **Frozen plans** (decision 9, `amend`): is `--owner-instructed` the
   right guard, or should `amend` refuse frozen plans outright outside
   living sections?
6. **Versions.** The tool is an application, but its JSON (decision 12)
   is an interface flankr may come to depend on. Treat the JSON schema as
   a public API under Rule 5 (`VERSIONS.md`, tags, the `schema` number
   bumped on a breaking change), or only bump `schema`?
7. **Living sections in front matter.** flankr names them in amendments,
   not in front matter. Adopt `living_sections:` as an optional key (as
   proposed, and add it to Rule 1.6's wording), or detect them only from
   amendment subjects?
8. **Install by symlink.** A symlink makes `~/.claude/rules/` follow this
   repository's working tree, uncommitted edits included. Alternatively
   `rules install` could copy the committed file (`git show
   HEAD:rules/CRITICAL_RULES.md`) and `check-agents` could report when the
   copy is stale.
9. **This project's `AGENTS.md` and the rules file in one commit.** The
   project section of `AGENTS.md` says a change to the rules is made in
   `rules/CRITICAL_RULES.md` and `AGENTS.md` in the same commit, as an
   exception to Rule 3.1, so they never differ at a commit. Keep that
   exception, or commit them separately?

## Amendment — 2026-10-27 12:59 EDT: status: Superseded (by tpt's plan ../tpt/docs/design/20261027_01_TPT_PLAN.md)

Agreed with the owner on 2026-10-27. This plan is superseded before any of
it was implemented by `../tpt/docs/design/20261027_01_TPT_PLAN.md`, the first plan of a new project, `tpt`
(`~/src/tpt`). This repository keeps only the canonical rules.

What moved where:

- The tool is named `tpt` (tmzt's planning tool), module
  `github.com/tmzt/tpt`, built from `cmd/tpt` (decisions 1 and 2 here; its
  decisions 1 and 2).
- Root finding, plan parsing, status values and naming a plan (decisions
  3–6) carry over (its decisions 3–6). Living sections are read from
  front matter and from amendment subjects; `NN` alone is today's plan.
- Timestamps (decision 7) carry over for reading (its decision 7). Today is
  the local date unless `--time-offset` or `TPT_TIME_OFFSET` says
  otherwise. The clock-behind refusal goes with the write commands.
- `plans list`, `show`, `times` and `new` carry over, with filters added
  to `list` (its decision 8). `plans amend`, `plans status`,
  `changes list` and `changes add`, the write checks and transition table
  (decisions 8 and 9 in part) are dropped: agents make those changes by
  hand, following the rules.
- `check` carries over as a list of read-only checks (its decision 9).
  `check-agents` (decision 11) requires the exact rules text in every
  project, now that the rules are language-agnostic (its decision 10).
- JSON (decision 12) carries over, described in the plan and in
  `tpt help json`, not a separate spec (its decision 11). Exit codes
  (decision 13) carry over, trimmed (its decision 13).
- `install` and the skill (decisions 14 and 15) carry over, linking to
  `~/src/rules/rules/CRITICAL_RULES.md` and `skills/tpt` (its decisions 12
  and 14).
- Open questions: 1 (name), 2 (module path), 4 (adjusted rules text),
  6 (versions), 7 (living sections) and 8 (install by symlink) are
  answered as above; 3 (`NN`) as today's plan; 5 (frozen plans) falls away
  with `amend`; 9 (this repository's rules file and `AGENTS.md` in one
  commit) is kept, in this repository's `AGENTS.md`.
- Correction to the sources above: flankr's `docs/design/` at `35ab194`
  holds 34 plans, not 35.
