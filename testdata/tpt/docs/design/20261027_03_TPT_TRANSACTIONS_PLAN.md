---
title: tpt transactions, writing new plans, amendments, status changes and CHANGES.md entries as the rules allow
date: 2026-10-27
status: Draft
covers:
  - "The write side of `tpt`: `tpt plans new`, `tpt plans amend`,
    `tpt plans status` and `tpt changes add`"
  - "The transaction every write goes through: read, prepare, verify the
    rules' invariants and the checks, confirm nothing changed on disk,
    write atomically, roll back on failure; `--dry-run` shows the diff"
  - "Written timestamps from the system clock, and refusing a clock behind
    the file's last timestamp"
  - "The guards the tool can enforce: the status transition table, frozen
    plans outside living sections, commits named for `Implemented` and
    `Retired`, a plan named by every `CHANGES.md` entry"
  - "Extending the skill to the write commands"
  - "Not covered: anything read-only (plan
    `20261027_02_TPT_QUERY_PLAN`, which this plan depends on); running
    `git`; editing a document's body or an earlier amendment, which no
    command does"
sources:
  - "Plan `20261027_01_TPT_PLAN` (Draft): `tpt plans new` (its decision 8
    and step 3), carried forward here"
  - "`~/src/rules` plan `docs/design/20261027_01_PLANS_TOOL_PLAN.md`
    (Superseded): `amend`, `status`, `changes add`, the write checks, the
    two-file write with restore, `CLOCK_BEHIND` and the transition table
    (its decisions 7–9 and 13, steps 4 and 5), dropped by plan 01 and
    carried forward here"
  - "Owner (2026-10-27): \"review the current plans taken from ~/src/rules
    related to this tool, adapt and split into the read-only/query side and
    the future transaction plans\"; earlier, on the rules plan: \"agents
    will still make changes via the CRITICAL RULES ... new makes sense,
    detailed transaction changes probably don't\""
  - "`~/src/rules` at `8ed8912`: `rules/CRITICAL_RULES.md`, Rules 0, 1.3–1.7,
    2, 3.2 and 4.3, which define what each write may change"
related:
  - docs/design/20261027_01_TPT_PLAN.md (the plan this one and plan 02
    split)
  - docs/design/20261027_02_TPT_QUERY_PLAN.md (parsing, naming, status
    references, checks, JSON and exit codes this plan builds on)
  - ~/src/rules/rules/CRITICAL_RULES.md (the canonical rules)
---

# tpt transactions, writing new plans, amendments, status changes and CHANGES.md entries as the rules allow

## 1. Goal

Writing a planning document by hand means typing a timestamp, a heading in
an exact form, a README row in step with the front matter, and touching
nothing else. Each is easy to get slightly wrong: a recalled time, a hyphen
for an em dash, a Status cell left behind. `tpt`'s write commands make
those mechanical parts exact, and refuse a write the rules do not allow.

What stays with the author: what a plan says, whether the owner has agreed
to a change (Rule 2), and committing (Rule 3). The tool cannot know whether
the owner agreed, so it never stands in for that agreement; it only makes
the agreed change in the form the rules require.

This plan comes after plan `20261027_02_TPT_QUERY_PLAN`, whose reading and
checking it reuses unchanged. The owner's earlier view was that detailed
transactions were probably not worth building; this plan sets them out so
that the decision can be made on a whole design, and nothing here is built
until the owner moves it to implementation.

## 2. Decisions

1. **Four commands, in the binary of plan 02:** `tpt plans new`,
   `tpt plans amend`, `tpt plans status`, `tpt changes add`. Each takes
   plan 02's common flags (`-C`, `--time-offset`, `--json`) and
   `--dry-run`. New packages:

   ```
   internal/txn/              the transaction (decision 2)
   internal/editor/           a body from stdin or $VISUAL/$EDITOR
   internal/plan/, internal/readme/, internal/changes/
                              gain functions that produce new contents;
                              they still never write
   ```

   `internal/txn` is the only package that writes inside the root.
2. **The transaction.** Every write command runs these phases, in order,
   and writes nothing until phase 5:
   1. **Read** each file it will touch (the plan, the README, or
      `CHANGES.md`), keeping its bytes, size, mode and modification time.
   2. **Prepare** the new contents of each file in memory.
   3. **Verify the invariants** of decision 3 for each file, comparing old
      and new bytes.
   4. **Verify the checks:** run plan 02's `tpt check` on the project as
      it would be after the write (the new contents overlaid on the files
      read). A problem that exists after and not before refuses the write
      (exit 1, `NEW_PROBLEM`, listing it). Problems already present are
      reported as warnings and do not refuse it.
   5. **Write:** confirm each file's size, modification time and bytes are
      still those read in phase 1 (else exit 5, `CHANGED_ON_DISK`, nothing
      written: another agent or editor got there first). Write each to a
      temporary file in the same folder, `fsync` it, keep the old mode,
      and rename it over the original. The plan is written before the
      README. If a later file fails, the earlier ones are restored to
      their phase 1 bytes (a new plan file is removed) and the command
      exits 4.

   `--dry-run` stops after phase 4 and prints a unified diff of each file
   (or puts it in the JSON), exit 0. There is no lock file: phase 5's
   comparison narrows the window to the renames, and the owner's projects
   are written by one agent per file at a time.
3. **What each command may change.**
   - `new`: the plan file must not exist (created with `O_EXCL`); the
     README changes only by one row appended to the table.
   - `amend`, `changes add`: the new contents start with the old contents
     byte for byte.
   - `status`: the plan's new contents equal the old with only the
     `status:` line inside the front matter replaced, plus an appended
     amendment; the README changes only in one row's Status cell and, with
     `--decision`, its Decision cell.
4. **Written timestamps.** Taken from the system clock, as
   `2006-01-02 15:04 MST` in the local zone (the same text as
   `date "+%Y-%m-%d %H:%M %Z"`). With `--time-offset`, the zone is written
   as `UTC` for a zero offset and as the numeric offset otherwise
   (`-0400`), both forms plan 02 reads. There is no way to set the instant.
   A timestamp earlier than the file's last one (its last amendment, or
   `CHANGES.md`'s last entry) refuses the write (exit 1, `CLOCK_BEHIND`),
   so a wrong clock is caught rather than recorded. Written dates
   (`tpt plans new`) are today, as plan 02 decision 8 defines it.
5. **`tpt plans new <title> --decision TEXT [--spec] [--name NAME]`.**
   - The name part is the title upper-cased, each run of characters other
     than `A-Z0-9` replaced by `_`, trimmed of `_`, cut to 48 characters at
     a `_`, then `_PLAN` appended unless `--spec` (not doubled when it
     already ends so); `--name` overrides it.
   - `NN` is one more than the highest among today's files, `01` if none.
   - The file holds:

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
   - The README gets one row appended to its table,
     `| [<title>](docs/design/<file>) | <today> | Draft | <decision> |`,
     with `|` in the decision written `\|`.
   - It prints the new file's path. The body is the author's to fill
     before the first commit; until the file is committed, it is a new
     file and Rule 1.4 does not yet apply.
6. **`tpt plans amend <name> <subject>`.** Appends
   `\n## Amendment — <now>: <subject>\n\n<body>\n`, with exactly one blank
   line between the old last line and the heading. The body is read from
   stdin when stdin is not a terminal, otherwise from `$VISUAL`, then
   `$EDITOR`, then `vi`, on a temporary file; a body of only whitespace
   cancels with exit 1 (`EMPTY_BODY`) and nothing written.
   - **Frozen plans** (Rule 1.5): on a plan whose status is
     `In implementation`, `Implemented` or `Retired`, `amend` requires
     `--owner-instructed`, unless the subject ends in
     `(living section <X>)` for a living section the plan already has
     (plan 02 decision 5), which Rule 1.6 keeps open. Without either: exit
     1, `FROZEN`.
   - `--owner-instructed` is the author's statement, not proof; the tool
     records nothing extra for it.
   - A status change is not an amendment made with `amend`: a subject
     starting `status:` is refused (exit 2) with a pointer to
     `tpt plans status`.
7. **`tpt plans status <name> <status> [--by <name>] [--subject S]
   [--decision TEXT]`.** In one transaction: replaces the front-matter
   `status:` line, appends the status-change amendment (body as for
   `amend`), and replaces the README row's Status cell (and Decision cell
   with `--decision`).
   - `<status>` is a base status, matched case-insensitively. `Superseded`
     and `Retired` require `--by`, resolved as in plan 02 decision 7 within
     this project, or as a path that may leave the root (plan 02 decision
     6); the referenced file must exist. The front matter gets the base
     name (or the path, when external); the README Status cell gets
     `Superseded (by [<title>](<link>))`, the title read from the
     referenced file's front matter.
   - Allowed changes; anything else exits 1, `BAD_TRANSITION`:

     | From | To |
     | --- | --- |
     | `Draft` | `Hold`, `In implementation`, `Superseded` |
     | `Hold` | `Draft` |
     | `In implementation` | `Implemented`, `Retired` |
     | `Implemented` | `Retired` |

   - The default subject is `status: <new status>`, and for
     `In implementation`
     `status: In implementation; implementation started, the document is now immutable`
     (Rule 1.5). `--subject` replaces it.
   - For `Implemented` and `Retired`, the body must name at least one
     commit (`\b[0-9a-f]{7,40}\b`), as Rule 1.3 asks; otherwise exit 1,
     `NO_COMMIT`.
   - Rule 3.2 puts the `In implementation` change in the commit that
     starts implementing the plan; the tool does not commit, and the skill
     says to run it just before that commit.
8. **`tpt changes add <subject> --plan <name> [--plan <name>…]`.** Appends
   `\n## <now> — <subject>\n\nPlan: [<title>](docs/design/<file>)…\n\n<body>\n`
   (plans comma-separated), body as for `amend`. `--plan` is required
   (Rule 0.2); `--plan none` writes no plan line, for entries such as
   adopting the rules. An empty `CHANGES.md` gets the entry with no
   leading blank line; a missing one is created.
9. **JSON** (additive to plan 02 decision 12, `schema` stays 1). Every
   write command prints `{"schema": 1, "dry_run": false, "written":
   ["docs/design/...", "README.md"], "timestamp": "2026-10-27 12:40 EDT",
   "plan": {...}, "entry": null, "diffs": [{"file", "diff"}],
   "warnings": [{"code", "severity", "file", "line", "message"}]}`.
   `written` is empty and `diffs` filled with `--dry-run`; `entry` is set,
   and `plan` null, for `changes add`; `timestamp` is null for `new`.
   `tpt help json` describes these shapes.
10. **Exit codes** (additive to plan 02 decision 14): 1 also covers a
    write refused by the rules (`BAD_TRANSITION`, `CLOCK_BEHIND`,
    `FROZEN`, `EMPTY_BODY`, `NO_COMMIT`, `NEW_PROBLEM`); 4 also covers a
    file not writable and an editor that failed; **5** is
    `CHANGED_ON_DISK`.
11. **The skill.** `skills/tpt/SKILL.md` gains: create a plan with
    `tpt plans new`; once the owner has agreed (Rule 2), make the agreed
    change as one amendment with `tpt plans amend`, change a status with
    `tpt plans status`, and add a `CHANGES.md` entry with
    `tpt changes add`; use `--dry-run` to show the owner the change first;
    never use `--owner-instructed` unless the owner said so in this
    session.
12. **No `git`.** The tool never runs `git`; staging and committing stay
    with the author, naming their paths (Rule 3.3).

## 3. Steps

This plan starts after plan 02's step 3 (`tpt check`) is implemented.
Before step 1, an entry in `CHANGES.md` names this plan. Step 1's commit
sets `status: In implementation`, appends the amendment saying
implementation has started and the document is immutable, and updates the
README row's Status cell. Each step is one commit passing the gates in
`AGENTS.md`.

1. **The transaction and `tpt plans new`.** `internal/txn`, decisions 2–5,
   the README row append.
   **Done when:** tests on a temporary project show the next `NN` for
   today (and for `--time-offset UTC` on a local evening), the file's
   contents, the README row appended with nothing else changed, an
   existing file refused, the plan file removed when the README can't be
   written, `CHANGED_ON_DISK` when the README is modified between phases
   1 and 5, `--dry-run` writing nothing and printing the diff, and
   `tpt check` passing afterwards.
2. **`tpt plans amend` and `tpt changes add`.** `internal/editor`,
   decisions 6 and 8.
   **Done when:** tests show an amendment appended with one blank line
   before it and the file's old bytes unchanged; a body from a pipe and
   from a fake `$EDITOR` script; an empty body writing nothing; a frozen
   plan refused without `--owner-instructed` and allowed for an existing
   living section; a `status:` subject refused; a clock behind the last
   amendment refused; `changes add` requiring `--plan` and writing into an
   empty `CHANGES.md` with no leading blank line; and `tpt check` passing
   after each.
3. **`tpt plans status`.** Decision 7.
   **Done when:** tests show only the `status:` line changed, the
   amendment appended and only the row's Status cell (and Decision cell
   with `--decision`) changed; every disallowed transition refused;
   `Superseded`/`Retired` requiring `--by`, writing the base name in the
   front matter and the titled link in the README, and an external `--by`
   path written as a path; `Implemented` refused without a commit; a
   README that can't be written leaving the plan as it was; and
   `tpt check` passing after each.
4. **The skill.** Decision 11.
   **Done when:** a Claude Code session in flankr, asked to record an
   agreed amendment, runs `tpt plans amend --dry-run`, shows the diff,
   then runs it, and the result passes `tpt check`.

Steps run in order.

## 4. Open questions for the owner

1. **`tpt plans new` here or in plan 02?** It is a write, so it is here,
   behind the transaction. If it is wanted sooner, step 1 of this plan
   could start right after plan 02's step 3 while steps 2–4 wait.
2. **`Draft` or `Hold`?** This plan is `Draft`, to be worked out. `Hold`
   would say plainly that no part is built until the owner returns it to
   `Draft`, matching "future".
3. **Frozen plans:** is `--owner-instructed` the right guard, or should
   `amend` refuse frozen plans outright outside living sections, leaving
   those amendments to be written by hand?
4. **One transaction plan, or several?** Steps 2 and 3 could each be their
   own later plan, so that, for example, `new` and `changes add` are built
   and `status` waits.
