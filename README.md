# tpt

`tpt` (tmzt's planning tool) is a small Go command-line tool for the
planning documents kept under tmeade's (GitHub: tmzt) critical rules: specs
and plans in `docs/design/`, their amendments, and the README's decision
table. It lists and filters plans, shows a plan and its exact amendment
times, creates new plans, and checks a project's documents and `AGENTS.md`
against the rules. Every other change to a plan is made by hand, following
the rules.

The rules themselves live in their canonical repository,
`github.com/tmzt/rules` (`~/src/rules`).

The tool is planned, not built; see the decision table below.

## Documentation

The project is registered with repowiki (`~/src/repowiki`) through
[`repowiki.toml`](repowiki.toml).

## Architectural decisions

| Document | Date | Status | Decision |
| --- | --- | --- | --- |
