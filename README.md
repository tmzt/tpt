# tpt

`tpt` (tmzt's planning tool) is a small Go command-line tool for the
planning documents kept under tmeade's (GitHub: tmzt) critical rules: specs
and plans in `docs/design/`, their amendments, and the README's decision
table. It lists and filters plans, shows a plan and its exact amendment
times and those of `CHANGES.md`, and checks a project's documents and
`AGENTS.md` against the rules, without changing any of them. New plans,
amendments, status changes and `CHANGES.md` entries are made by hand,
following the rules; a later plan may let `tpt` make them.

The rules themselves live in their canonical repository,
`github.com/tmzt/rules` (`~/src/rules`).

The read-only side is being built; see the decision table below.

## Documentation

The project is registered with repowiki (`~/src/repowiki`) through
[`repowiki.toml`](repowiki.toml).

## Architectural decisions

| Document | Date | Status | Decision |
| --- | --- | --- | --- |
| [tpt, a Go CLI for listing, reading and creating planning documents](docs/design/20261027_01_TPT_PLAN.md) | 2026-10-27 | Superseded (by [tpt queries, listing, reading and checking planning documents without changing them](docs/design/20261027_02_TPT_QUERY_PLAN.md)) | A standard-library Go binary lists and filters plans, shows them and their exact amendment times, creates new plans with their README row, and checks documents and `AGENTS.md` read-only; amendments and status changes stay manual under the rules. Superseded before implementation: split into the read-only query plan and the transactions plan, which takes `tpt plans new`. |
| [tpt queries, listing, reading and checking planning documents without changing them](docs/design/20261027_02_TPT_QUERY_PLAN.md) | 2026-10-27 | In implementation | The read-only side of plan 01: `tpt plans list\|show\|times`, `tpt changes list`, `tpt check` with named codes, `tpt check-agents`, `install` and the skill, never writing inside a project, with status references that point into another repository. In implementation, approved by the owner on 2026-10-28. |
| [tpt transactions, writing new plans, amendments, status changes and CHANGES.md entries as the rules allow](docs/design/20261027_03_TPT_TRANSACTIONS_PLAN.md) | 2026-10-27 | Draft | The write side, after plan 02: `new`, `amend`, `status` and `changes add`, each one checked transaction (invariants, no new `tpt check` problems, unchanged on disk, atomic write with rollback, `--dry-run`), stamped from the clock, with the transition table and frozen-plan guard. Draft, future work for the owner to decide on. |
