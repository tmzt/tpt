# tpt

`tpt` (tmzt's planning tool) is a small Go command-line tool for the
planning documents kept under tmeade's (GitHub: tmzt) critical rules: specs
and plans in `docs/design/`, their amendments, and the README's decision
table. It lists and filters plans, shows a plan and its exact amendment
times and those of `CHANGES.md`, and checks a project's documents and
`AGENTS.md` against the rules, without changing any of them. New plans,
amendments, status changes and `CHANGES.md` entries are made by hand,
following the rules; a later plan may let `tpt` make them.

The rules themselves are published at
<https://github.com/tmzt/rules> (checked out at `~/src/rules`), dedicated
to the public domain under CC0 1.0, or available under the MIT License
where CC0 is not accepted (`CC0-1.0 OR MIT`).

The read-only side is built, including `tpt plans tree`; writing plans
waits for a later plan. See the decision table below.

## Building

```sh
GOBIN=~/.local/bin go install ./cmd/tpt    # onto PATH, beside the other tools
tpt install                                # ~/.claude/rules/CRITICAL_RULES.md -> ~/src/rules
tpt install --skill                        # the skill built into tpt -> ~/.claude/skills/tpt
```

Go 1.26, standard library only. Before each commit: `gofmt -l .` prints
nothing, `go vet ./...` and `go test ./...` pass (see `AGENTS.md`).

## Usage

```sh
tpt plans list --status "in implementation"   # plans, oldest first
tpt plans show query                          # front matter, headings, amendments
tpt plans times 20261027_02                   # exact amendment timestamps
tpt changes list --since -7d                  # CHANGES.md entries
tpt check [--strict]                          # documents against the rules
tpt plans tree [<name> --invert]              # which plans replaced or gathered which
tpt check-agents --diff                       # AGENTS.md against the rules text
tpt -C ~/src/flankr plans list                # another project, as with git -C
tpt install [--skill] [--dry-run]             # link ~/.claude/rules, or write the skill
```

Every command takes `--json`; `tpt help json` describes the shapes, and
`tpt help <command>` its flags. `check` and `check-agents` also warn
when this machine's Claude configuration is not using the current rules
or lacks the skill; warnings exit 0 unless `--strict` is given. `testdata/` holds the sample projects the
tests read.

## Documentation

The project is registered with repowiki (`~/src/repowiki`) through
[`repowiki.toml`](repowiki.toml).

## License

Licensed under either of

- Apache License, Version 2.0 ([LICENSE-APACHE](LICENSE-APACHE) or
  <http://www.apache.org/licenses/LICENSE-2.0>)
- MIT license ([LICENSE-MIT](LICENSE-MIT) or <http://opensource.org/licenses/MIT>)

at your option.

The sample projects under `testdata/` are copies of other repositories'
documents (see [`testdata/README.md`](testdata/README.md)) and keep their
own terms: `testdata/rules/` is `CC0-1.0 OR MIT`, as its source is.

### Contribution

Unless you explicitly state otherwise, any contribution intentionally submitted
for inclusion in the work by you, as defined in the Apache-2.0 license, shall be
dual licensed as above, without any additional terms or conditions.

## Architectural decisions

| Document | Date | Status | Decision |
| --- | --- | --- | --- |
| [tpt, a Go CLI for listing, reading and creating planning documents](docs/design/20261027_01_TPT_PLAN.md) | 2026-10-27 | Superseded (by [tpt queries, listing, reading and checking planning documents without changing them](docs/design/20261027_02_TPT_QUERY_PLAN.md)) | A standard-library Go binary lists and filters plans, shows them and their exact amendment times, creates new plans with their README row, and checks documents and `AGENTS.md` read-only; amendments and status changes stay manual under the rules. Superseded before implementation: split into the read-only query plan and the transactions plan, which takes `tpt plans new`. |
| [tpt queries, listing, reading and checking planning documents without changing them](docs/design/20261027_02_TPT_QUERY_PLAN.md) | 2026-10-27 | In implementation | The read-only side of plan 01: `tpt plans list\|show\|times`, `tpt changes list`, `tpt check` with named codes, `tpt check-agents`, `install` and the skill, never writing inside a project, with status references that point into another repository. In implementation, approved by the owner on 2026-10-28. |
| [tpt transactions, writing new plans, amendments, status changes and CHANGES.md entries as the rules allow](docs/design/20261027_03_TPT_TRANSACTIONS_PLAN.md) | 2026-10-27 | Draft | The write side, after plan 02: `new`, `amend`, `status` and `changes add`, each one checked transaction (invariants, no new `tpt check` problems, unchanged on disk, atomic write with rollback, `--dry-run`), stamped from the clock, with the transition table and frozen-plan guard. Draft, future work for the owner to decide on. |
| [tpt plans tree, which plans superseded, retired or consolidated others, as a tree an LLM can read](docs/design/20261113_01_TPT_TREE_PLAN.md) | 2026-11-13 | Implemented | `tpt plans tree` prints the plans as a forest, each superseded, retired or consolidated plan a child of the plan that replaced or gathered it, like `cargo tree`: every line names its relation, plan, status and title, with `--invert` for a plan's line of succession and a nested `--json`; also checks Rule 1.8's front-matter list. Implemented on 2026-11-13. |
