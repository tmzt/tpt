---
title: tpt plans tree, which plans superseded, retired or consolidated others, as a tree an LLM can read
date: 2026-11-13
status: Implemented
covers:
  - "The links between plans: a `Superseded`, `Retired` or `Consolidated
    (by <plan>)` status, and a `consolidates:` or `supersedes:` list in
    the replacing plan's front matter"
  - "`tpt plans tree`: the plans as a forest, each replaced or gathered
    plan a child of the plan that replaced or gathered it, printed like a
    package manager's dependency tree (`cargo tree`, `npm ls`), with every
    line readable on its own"
  - "`--invert` for a plan's line of succession, `--depth`, `--linked`,
    `--prefix depth`, `--charset ascii` and a nested `--json`"
  - "The parts of Rule 1.8 the tool can check: the consolidating plan's
    front-matter list against the gathered plans' statuses, references
    that name no file, and cycles"
  - "The `parents` and `children` of each plan in `plans list` and
    `plans show`, and the skill"
  - "Not covered: checking Rule 1.8's accounting section, whose heading
    the rules do not fix (open question 2); writing statuses or
    amendments (plan `20261027_03_TPT_TRANSACTIONS_PLAN`)"
sources:
  - "Owner (2026-11-13): \"update with support for the new consolidated-by
    status this should also include a plan for a hierarchial view showing
    the consolidated plans as children and clearly readable by LLMs as
    such, similar to package manager dep trees\""
  - "`~/src/rules` at `e483cb2`: `rules/CRITICAL_RULES.md`, Rule 1.3's
    `Consolidated (by <plan>)` and Rule 1.8, consolidating the open steps
    of several plans"
  - "`~/src/libmorph` `docs/design/20261022_06_KEY_STORE_PLAN.md`: a
    replacing plan naming the plan it replaced in a `supersedes:`
    front-matter list, as `<path> (<note>)`"
  - "`cargo tree` (`--invert`, `--depth`, `--prefix depth`, `--charset
    ascii`, `(*)` for a subtree already shown) and `npm ls`"
related:
  - docs/design/20261027_02_TPT_QUERY_PLAN.md (parsing, naming, status
    references, checks, JSON and exit codes this plan builds on; its
    `Consolidated` departure is in `CHANGES.md`, 2026-11-13 10:07 EST)
  - docs/design/20261027_03_TPT_TRANSACTIONS_PLAN.md (its status
    transition table predates `Consolidated`; see open question 3)
  - ~/src/rules/rules/CRITICAL_RULES.md (the canonical rules)
---

# tpt plans tree, which plans superseded, retired or consolidated others, as a tree an LLM can read

## 1. Goal

A project's plans form a history: one plan is superseded by another, a
second is retired by a third, and since Rule 1.8 several half-done plans
can be gathered into one consolidating plan. The status line of each
replaced plan points at its replacement, but nothing shows the whole
shape at once. To find what is current, a reader, or an agent, follows
`(by …)` references one file at a time and can stop one link too early,
citing a plan whose open steps now live somewhere else.

`tpt plans tree` prints that history as a tree, the way `cargo tree`
prints dependencies. Each plan is a parent of the plans it replaced or
gathered. An agent reading any one line, without the lines around it,
can tell which plan it names, how that plan relates to its parent, and
what its status is.

The command only reads, like everything in plan
`20261027_02_TPT_QUERY_PLAN`.

## 2. Decisions

1. **Links.** A link runs from a parent plan P to a child plan C when
   either holds:
   - C's status is `Superseded (by P)`, `Retired (by P)` or
     `Consolidated (by P)`, its reference resolving to P as in plan 02,
     decision 6;
   - P's front matter lists C under `consolidates:` or `supersedes:`.

   Each list entry is a reference in the form plan 02 decision 6
   resolves: a file name, a path or a base name. A parenthesised note may
   follow it, as libmorph writes it:
   `docs/design/20261022_05_KEY_STORE_PLAN.md (its body, consolidated here)`.
   The reference is the entry's first word, or the link target if the
   entry starts with a Markdown link. Rule 1.8.1 requires a consolidating
   plan to name in its front matter every document it gathers from. This
   plan names that key `consolidates:` (open question 1).
2. **Relations.** Each link has one relation, named from the parent's
   side, as one hyphenated word so it reads as a single token:

   | Relation | When |
   | --- | --- |
   | `supersedes` | C is `Superseded (by P)` |
   | `retires` | C is `Retired (by P)` |
   | `consolidates` | C is `Consolidated (by P)` |
   | `consolidates-part` | P lists C under `consolidates:`, and C keeps its own status because it still has open steps (Rule 1.8.3) |

   A link found both ways, from the status and from the list, is one
   link, and its relation comes from the status.
3. **The forest.** A root is a plan with no parent in the project.
   Roots, and the children under each parent, are ordered oldest first
   (date, then `NN`, as `plans list` orders them).
   - A plan with two parents, gathered in part by two consolidating plans,
     is shown in full under the first parent in that order. Under each
     later parent it is shown once more with `(*)` and no children, as
     `cargo tree` does.
   - A parent in another repository (a `(by ../tpt/…)` status) is a root,
     marked `(external)` with its relative path. Its title and status are
     read from the file if it exists, otherwise it is marked `(missing)`.
     It is not followed any further into that repository.
   - A reference that resolves to no file is shown as a child marked
     `(missing)`. `tpt check` reports it as an error (decision 7).
   - A plan already on the path from its root is shown with `(cycle)` and
     no children. `tpt check` reports the cycle as an error (decision 7).
4. **Text output.** Two comment lines come first, so that a reader given
   only the output knows how to read it. A line starting with `#` is
   never a plan:

   ```text
   # tpt plans tree: each plan above the plans it superseded, retired or consolidated
   # line: [<relation>] <plan> [<status>] <title>; (*) shown above, (external) another repository, (missing) no such file
   20261020_01_KEY_STORE_PLAN [In implementation] Key store
   ├── consolidates 20261012_02_VAULT_PLAN [Consolidated] Vault handles
   │   └── supersedes 20261010_01_VAULT_DRAFT_PLAN [Superseded] First vault draft
   └── consolidates-part 20261015_01_SECURE_STORE_PLAN [In implementation] Secure store
   20261027_02_RELAYED_REQUESTS_PLAN [Draft] Requests relayed by a tool
   ```

   - A root line has no relation. Every child line starts with its
     relation.
   - `<plan>` is the base name, which `tpt plans show` accepts (plan 02,
     decision 7).
   - `[<status>]` is `status_base`, because the parent is the `(by …)`
     part. A status that is not valid is printed whole, with `(bad
     status)` after it.
   - The title is the front matter's, unshortened.
   - `--no-header` leaves out the two comment lines.
5. **Options.** `tpt plans tree [<name>] [--invert] [--depth N]
   [--linked] [--prefix indent|depth] [--charset utf8|ascii]
   [--no-header] [--json]`:
   - With `<name>` (named as plan 02, decision 7), only the tree rooted at
     that plan is printed.
   - `--invert` needs `<name>`. It prints the plan's line of succession:
     the plan, then each plan that replaced or gathered it, up to a root,
     with each relation named from the child's side
     (`superseded-by`, `retired-by`, `consolidated-by`,
     `consolidated-part-by`). This answers "is this plan still current,
     and if not, where did its work go?" (`cargo tree --invert`).
   - `--depth N` stops below depth `N`; roots are depth 0.
   - `--linked` leaves out plans with neither parent nor child.
   - `--prefix depth` prints each line's depth and a space in place of
     the tree drawing, as `cargo tree --prefix depth` does, for readers
     that lose track of box-drawing characters:
     `1 consolidates 20261012_02_VAULT_PLAN [Consolidated] Vault handles`.
     `--prefix indent` (the default) draws the tree.
   - `--charset ascii` draws with `|--`, `` `-- `` and `|   ` in place of
     `├──`, `└──` and `│   `.
6. **JSON** (additive to plan 02 decision 12, `schema` stays 1):

   ```json
   {"schema": 1, "root": "/abs/root", "roots": [
     {"file": "docs/design/20261020_01_KEY_STORE_PLAN.md",
      "base": "20261020_01_KEY_STORE_PLAN", "title": "Key store",
      "status": "In implementation", "status_base": "In implementation",
      "relation": null, "external": false, "missing": false,
      "shown_above": false, "cycle": false,
      "children": [
        {"file": "docs/design/20261012_02_VAULT_PLAN.md",
         "relation": "consolidates", "...": "...", "children": []}]}]}
   ```

   `relation` is `null` on a root. With `--invert`, `relation` carries the
   child-side words of decision 5. `plans list` and `plans show` items
   gain `"parents": [{"file", "relation"}]` and `"children": [{"file",
   "relation"}]`, both always lists. `plans show`'s text output gains a
   `Parents:` and a `Children:` line when either list is non-empty.
7. **Checks** (added to plan 02 decision 10's table):

   | Code | Severity | When |
   | --- | --- | --- |
   | `CONSOLIDATED_NOT_LISTED` | error | C is `Consolidated (by P)`, P is in this project, and P's `consolidates:` does not list C (Rule 1.8.1) |
   | `LIST_REF` | error | a `consolidates:` or `supersedes:` entry resolves to no file |
   | `LIST_STATUS` | warning | P lists C under `supersedes:` but C is not `Superseded (by P)`; or under `consolidates:`, but C's status names another plan |
   | `STATUS_CYCLE` | error | following the links from a plan leads back to it |

   Rule 1.8's other requirements (the accounting of every open step, one
   **Done when:** replacing the gathered ones, something the sources did
   not say) are judgements about the text, and stay with the author and
   the owner.
8. **The skill.** `skills/tpt/SKILL.md` gains: before citing or
   continuing a plan, run `tpt plans tree <name> --invert`. A plan with a
   parent is not the current plan for its work; read the parent, and with
   `consolidates-part`, both.

## 3. Steps

Before step 1, an entry in `CHANGES.md` names this plan. Step 1's commit
sets `status: In implementation`, appends the amendment saying
implementation has started and the document is immutable, and updates the
README row's Status cell. Each step is one commit passing the gates in
`AGENTS.md`.

1. **Links and checks.** `internal/plan`: `Links(set)` returning each
   plan's parents and children with their relations (decisions 1 and 2),
   with external parents and missing references. `internal/check`: the
   codes of decision 7.
   **Done when:** unit tests build a project for each relation, a plan
   with two consolidating parents, an external parent, a missing
   reference and a cycle, and the links and codes come out as decisions 1,
   2 and 7 say; `tpt check` on this repository, `testdata/rules`,
   `testdata/tpt` and `testdata/flankr` reports no new problem.
2. **`tpt plans tree`.** Decisions 3–6, `tpt help json`.
   **Done when:** golden files fix the text output (both charsets and
   `--prefix depth`) and the `--json` of `tpt plans tree` and
   `tpt plans tree --linked` on a synthetic project with every relation,
   `(*)`, `(external)`, `(missing)` and `(cycle)`;
   `tpt -C testdata/tpt plans tree` shows plan 01 under plan 02 as
   `supersedes`; `tpt -C testdata/rules plans tree` shows the rules plan 01
   under the external tpt plan 01; and `--invert` from the oldest plan of
   the synthetic project prints its whole line of succession.
3. **`list`/`show` and the skill.** Decisions 6 (`parents`, `children`)
   and 8.
   **Done when:** the `plans list` and `plans show` goldens are
   regenerated, and their only change is the two new lists; the skill
   names only real commands (its existing test); and an agent given only
   the output of `tpt -C testdata/tpt plans tree`, with no other context,
   answers correctly which plan is current. The answer is recorded in
   `CHANGES.md` with the step's commit.

## 4. Open questions for the owner

1. **The front-matter key.** Rule 1.8.1 says the consolidating plan names
   what it gathers "in its front matter" but names no key. This plan
   reads `consolidates:`, and also `supersedes:`, which libmorph already
   uses. Should the rules fix the key? That is a change in `~/src/rules`,
   for the session that owns it.
2. **The accounting section.** If the rules fixed its heading (for
   example `## Consolidated steps`), `tpt check` could at least confirm it
   exists, and that it names every plan in `consolidates:`.
3. **Plan 03's transition table** has no `Consolidated`. Its own
   amendment is a separate proposal, made once this plan is settled.
4. **Relation words.** `consolidates-part` for a plan gathered in part:
   clear enough, or `consolidates-some-steps`?

## Amendment — 2026-11-13 10:16 EST: status: In implementation; implementation started, the document is now immutable

Approved by the owner on 2026-11-13 ("approve the tree plan and commit
it", then "keep consolidates-part, implement the tree plan"). Open
question 4 is answered: the relation stays `consolidates-part`. Step 1 is
implemented in the commit that adds this amendment. From here this
document changes only on the owner's explicit instruction (Rule 1.5);
departures are recorded in `CHANGES.md` (Rule 1.7).

## Amendment — 2026-11-13 10:20 EST: status: Implemented

Every step is done and its **Done when:** holds. The document stays
frozen.

- Step 1, links and checks: `0ffa677`, with `CHANGES.md` `82be558`
  (a list entry whose first word names no plan is prose).
- Step 2, `tpt plans tree`: `87f36ed`, with `CHANGES.md` `9395d60`
  (small departures in the text).
- Step 3, `parents`/`children` and the skill: `ccbdecc`, with
  `CHANGES.md` `3a233c1`, which records the agent's answers from the tree
  output alone.

Open questions 1–3 stay open: the front-matter key and the accounting
heading are for `~/src/rules`, and plan 03's transition table is a
separate proposal.
