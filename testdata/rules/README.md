# rules

`rules` is the canonical home of the shared critical rules for tmeade's
(GitHub: tmzt) projects: how plans and specs are written, amended and
frozen, how `CHANGES.md`, commits, evidence, the README's decision table
and versions are kept. Every project's `AGENTS.md` starts with these rules,
byte for byte, and every change to them is made here.

The planning tool first planned here is now its own project, `tpt`
(`~/src/tpt`).

## Layout

- [`rules/CRITICAL_RULES.md`](rules/CRITICAL_RULES.md): the shared rules,
  the canonical copy.
- [`AGENTS.md`](AGENTS.md): the same rules text, byte for byte, followed by
  this project's own section.
- [`CHANGES.md`](CHANGES.md): changes to the rules and planned work.
- [`docs/design/`](docs/design/): specs and plans.

## How the rules reach `~/.claude/rules/`

Claude Code reads the shared rules from `~/.claude/rules/CRITICAL_RULES.md`,
included from `~/.claude/CLAUDE.md`. Today that file is a separate copy,
updated by hand after each change here. `tpt install` (planned) will make it
a symlink to `rules/CRITICAL_RULES.md`. Until then, compare the two with:

```sh
cmp ~/.claude/rules/CRITICAL_RULES.md rules/CRITICAL_RULES.md
```

## Documentation

The project is registered with repowiki (`~/src/repowiki`) through
[`repowiki.toml`](repowiki.toml).

## Architectural decisions

| Document | Date | Status | Decision |
| --- | --- | --- | --- |
| [The rules tool, a Go CLI for reading and modifying planning documents](docs/design/20261027_01_PLANS_TOOL_PLAN.md) | 2026-10-27 | Superseded (by [tpt, a Go CLI for listing, reading and creating planning documents](../tpt/docs/design/20261027_01_TPT_PLAN.md)) | A standard-library Go binary, `rules`, lists, shows and times plans, writes new plans, amendments, status changes and `CHANGES.md` entries only as the rules allow (clock-stamped, append-checked), checks the README table and `AGENTS.md` against the shared rules, and has `--json` for programs; superseded before implementation by tpt's first plan, in its own project with a smaller, mostly read-only scope. |
| [Requests relayed by a tool, marked "via (tool):"](docs/design/20261027_02_RELAYED_REQUESTS_PLAN.md) | 2026-10-27 | Draft | A new rules section: `via (tool):` marks a message a tool relayed, and the agent decides whether it represents the owner's input; authenticated flankr sessions are trusted; only messages typed into the session count, with no more authority than the owner's own; replaces the Voice agents line flankr proposed. Draft, for discussion. |
