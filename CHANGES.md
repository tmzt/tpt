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

## 2026-11-13 10:07 EST — the Consolidated (by <plan>) status

Plan: [tpt queries, listing, reading and checking planning documents without changing them](docs/design/20261027_02_TPT_QUERY_PLAN.md)

A departure from decision 6, on the owner's instruction (2026-11-13):
"update with support for the new consolidated-by status". The rules gained
a seventh status, `Consolidated (by <plan>)`, and Rule 1.8, in
`~/src/rules` `e483cb2`.

- `Consolidated (by <ref>)` is a valid status, with `status_base`
  `Consolidated`. Its reference resolves, and is checked
  (`BAD_STATUS_REF`), and compared with the README's Status cell, like
  `Superseded` and `Retired`.
- `--status consolidated` filters on it as on any other status.
- Rule 1.8's other requirements (the consolidating plan's front matter and
  its accounting of every open step) are not checked by this change; a
  new plan takes them up.

## 2026-11-13 10:13 EST — tpt plans tree is implemented

Plan: [tpt plans tree, which plans superseded, retired or consolidated others, as a tree an LLM can read](docs/design/20261113_01_TPT_TREE_PLAN.md)

- The owner approved the plan (2026-11-13), kept `consolidates-part`
  (its open question 4), and asked for it to be implemented: "keep
  consolidates-part, implement the tree plan".
- Its three steps follow, one commit each. Open questions 1–3 stay open:
  the front-matter key and the accounting heading are for `~/src/rules`,
  and plan 03's transition table is a separate proposal.

## 2026-11-13 10:16 EST — plan 20261113_01, step 1: a list entry whose first word names no plan is prose

Plan: [tpt plans tree, which plans superseded, retired or consolidated others, as a tree an LLM can read](docs/design/20261113_01_TPT_TREE_PLAN.md)

- Decision 1 takes a `consolidates:` or `supersedes:` entry's first word
  as its reference. In `~/src/libmorph` some entries are prose naming
  another repository's plan ("libmobile docs/design/…_PLAN.md", "the key
  store half of libdevice …"), and their first word reported a false
  `LIST_REF` error.
- An entry is a reference only when its first word (or its leading
  Markdown link's target) ends in `.md`, contains `/`, or starts
  `YYYYMMDD_NN_`. Any other entry is prose: it makes no link and is not
  checked.

## 2026-11-13 10:18 EST — plan 20261113_01, step 2: small departures in tpt plans tree's text

Plan: [tpt plans tree, which plans superseded, retired or consolidated others, as a tree an LLM can read](docs/design/20261113_01_TPT_TREE_PLAN.md)

- Decision 4 gives one header for every tree. With `--invert` the first
  line would say the opposite of what follows, so it reads instead
  "# tpt plans tree --invert: a plan above each plan that superseded,
  retired or consolidated it". The legend line is unchanged.
- Decision 3 marks an external node "`(external)` with its relative
  path". It is printed as one mark, `(external: ../tpt/docs/design/….md)`,
  after the title, with the other marks.
- Decision 4: a status that is not valid is printed whole in the brackets,
  and `(bad status)` comes after the title, with the other marks, so a
  title never follows a mark.
- Decision 5: a plan cut off by `--depth` is not counted as shown, so it
  is not marked `(*)` where it appears again in full. Only plans no root
  leads to (those on a cycle) are started from as extra roots.

## 2026-11-13 10:20 EST — plan 20261113_01, step 3: parents and children, the skill, and an agent reading the tree cold

Plan: [tpt plans tree, which plans superseded, retired or consolidated others, as a tree an LLM can read](docs/design/20261113_01_TPT_TREE_PLAN.md)

- Step 3's **Done when:** asks for an agent, given only the output of
  `tpt -C testdata/tpt plans tree`, to say which plan is current. A fresh
  agent (Haiku, no tools, no other context) was given that output and
  asked whether `20261027_01_TPT_PLAN` is current. It answered: "No.
  20261027_01_TPT_PLAN is Superseded by 20261027_02_TPT_QUERY_PLAN, which
  is In implementation. Read 20261027_02_TPT_QUERY_PLAN instead", and named
  `20261027_02_TPT_QUERY_PLAN` and `20261027_03_TPT_TRANSACTIONS_PLAN`
  as the plans not replaced. Both are correct.
- Given the `testdata/tree` sample's tree as well, it followed
  `VAULT_DRAFT` → `VAULT` → `KEY_STORE`, said `SECURE_STORE` was
  gathered in part by two plans and keeps work of its own, named the
  external plan, and flagged `(missing)`, `(bad status)` and the cycle.
  It also called `Consolidated` "not one of the statuses the rules
  define", from its own knowledge, which predates the status, not from the
  output.
- Decision 6: in `plans list` and `plans show`, a parent's `relation`
  is named from the plan's own side (`superseded-by`, …), as with
  `--invert`, and a child's as in the tree (`supersedes`, …).
  `plans show`'s text prints them as lowercase `parents:` and
  `children:` lists, one `<relation> <file>` per line, like its other
  lists, rather than as `Parents:` and `Children:` lines.

## 2026-11-13 10:20 EST — the skill is embedded in the binary; tpt install --skill runs anywhere

Plan: [tpt queries, listing, reading and checking planning documents without changing them](docs/design/20261027_02_TPT_QUERY_PLAN.md)

A departure from decision 13 and step 6, on the owner's instruction
(2026-11-13): "why does --skill need this repo? it should be bin included
in the binary".

- `skills/tpt/SKILL.md` is embedded in `tpt` (`go:embed`, in a new
  package `skills`). `tpt install --skill` writes it to
  `~/.claude/skills/tpt/SKILL.md` and no longer needs to run from tpt's
  repository.
- No `~/.claude/skills/tpt`: it is created and `SKILL.md` written.
  Already holding the same `SKILL.md`, whether a directory or a symlink
  (such as the link to `~/src/tpt/skills/tpt` the old `--skill` made):
  nothing to do. A `SKILL.md` that differs, or anything else in the way:
  a warning with the diff, nothing changed (exit 0, 1 with `--strict`),
  as for the rules link.
- The rules link is unchanged: it still links to the `~/src/rules`
  checkout, the canonical copy.

## 2026-12-04 13:30 EST — folded and literal block scalars in front matter

Plan: [tpt queries, listing, reading and checking planning documents without changing them](docs/design/20261027_02_TPT_QUERY_PLAN.md)

A departure from decision 5 (the YAML subset), on the owner's instruction
(2026-12-04): "go ahead with 1-3". 185 values in 91 front matters across
the owner's projects are written `key: >`, which tpt reported as
`FM_PARSE`: 55 of the 84 parse errors found.

- A key's value may be a block scalar: `>` or `>-` (folded), `|` or `|-`
  (literal), with nothing after it on the key's line. It is the lines
  after the key indented more than column 0, up to the next line that is
  not; their indent is the first line's, and a non-blank line indented
  less than that is an error with its line.
- Folded: lines are joined with single spaces; each blank line between
  them is a line break; lines indented more than the first keep their
  extra indent and their line breaks, as in YAML. Literal: the lines as
  they are, joined with line breaks.
- tpt trims values as it does other scalars, so no value ends in a line
  break: `>` and `>-` give the same value, as do `|` and `|-`.
- Indentation indicators (`>2`), keep chomping (`>+`) and block scalars in
  list items stay outside the subset: `FM_PARSE` with their line.

## 2026-12-04 18:46 EST — block scalars in list items; testdata/flankr replaced by a libmorph subset and a made-up sample

Plan: [tpt queries, listing, reading and checking planning documents without changing them](docs/design/20261027_02_TPT_QUERY_PLAN.md)

Departures from decision 5 and step 2, on the owner's approval
(2026-12-04): "approve".

- **Block scalars in list items.** A list item may be `- >`, `- >-`,
  `- |` or `- |-` with nothing after it: the lines after it indented more
  than its `-`, read as for a key's block scalar (the 13:30 EST entry).
  98 items in libcontrols and libmsdf are written `- >`; the 13:30 EST
  entry left them outside the subset.
- **`testdata/flankr/` is removed.** Its plans name private projects and
  machines. Step 2's **Done when:** ran against it; its tests now run
  against the two samples below.
- **`testdata/libmorph/`**: the 29 of libmorph's 41 plans (public,
  Apache-2.0) that name no private project, copied with `git archive` at
  `cccb11f` and never edited, without libmorph's README or `CHANGES.md`,
  which do. Every plan parses but one: `20261014_05_APP_LIMITS_REQUEST_PLAN.md`
  has a nested list, outside the subset, and its `FM_PARSE` at line 29 is
  tested. Statuses, amendments, `times` and the filters are compared with
  `grep` on it, as step 2 compared them on flankr.
- **`testdata/sample/`**: a made-up project with a README, a `CHANGES.md`
  and plans at every status, a living section, and front matter in each
  form of the subset. It holds the three kinds of mistake found in flankr
  (a README title differing from its plan's, two `CHANGES.md` entries out
  of order), for `check`'s golden file, and the plans the naming tests use.
- **An opt-in check of real projects:** with `TPT_CORPUS=<dir>`,
  `go test ./cmd/tpt -run Corpus` runs `tpt check` on each project under
  `<dir>` with a `docs/design/` and fails on each `FM_PARSE`, so a form of
  front matter tpt cannot read is found before it is in a sample. Other
  problems are logged, not failed. Without `TPT_CORPUS` it is skipped.

## 2026-12-21 16:47 EST — history rewritten without testdata/flankr, before publishing

Plan: [tpt queries, listing, reading and checking planning documents without changing them](docs/design/20261027_02_TPT_QUERY_PLAN.md)

On the owner's instruction (2026-12-21): "go ahead with filter-repo and
publish, keep private until I change it". The copy of flankr removed by
the 2026-12-04 18:46 EST entry was still in the history, from the commit
that added it (step 2 of this plan) on. `git filter-repo --path
testdata/flankr --invert-paths` removed it from every commit before the
first push; no commit had been pushed, so none on a shared branch was
rewritten.

Every commit from step 2 on has a new hash. Commits before it, such as
`f23d5e3`, which `testdata/README.md` names, keep theirs. The hashes the
tree plan's Implemented amendment cites, which is frozen, are now:

| Cited | Now | Commit |
| --- | --- | --- |
| `0ffa677` | `c63189e` | step 1 of plan 20261113_01, the links between plans and their checks |
| `82be558` | `d4eab3d` | `CHANGES.md`: plan 20261113_01, step 1 |
| `87f36ed` | `c9e16ee` | step 2 of plan 20261113_01, `tpt plans tree` |
| `9395d60` | `6a3ab82` | `CHANGES.md`: plan 20261113_01, step 2 |
| `ccbdecc` | `873069c` | step 3 of plan 20261113_01, parents and children, and the skill |
| `3a233c1` | `f290577` | `CHANGES.md`: plan 20261113_01, step 3 |
