## 2026-10-27 12:56 EDT — the rules become language-agnostic and name this repository as their canonical copy; the planning tool moves to its own project, `tpt`

Plan: none for the rules text (a change to `rules/CRITICAL_RULES.md`
itself, agreed with the owner on 2026-10-27);
[The rules tool, a Go CLI for reading and modifying planning documents](docs/design/20261027_01_PLANS_TOOL_PLAN.md)
for the tool.

- `rules/CRITICAL_RULES.md` gains "Where these rules live" (this
  repository, `github.com/tmzt/rules` at `~/src/rules`, is the canonical
  copy; every other copy is derived and never edited in place) and "A
  project's `AGENTS.md`" (the rules text byte for byte, then
  `# This project: <name>`). Rules 3.1, 3.4 and 5.1 lose their Rust-only
  wording and give examples for Rust, Go, TypeScript and Python. `AGENTS.md`
  takes the same text in the same commit.
- The planning tool becomes `tpt` (tmzt's planning tool), in its own
  repository, `github.com/tmzt/tpt` at `~/src/tpt`, with a smaller scope:
  listing and filtering plans, showing them and their times, creating new
  plans, and read-only checks. Agents keep making every other change by
  following the rules. The plan here is superseded by tpt's first plan, and
  this repository keeps only the rules.

## 2026-10-27 13:12 EDT — plan 20261027_02's `<tool>` placeholder replaced by `(tool)` in place

Plan: [Requests relayed by a tool, marked "via (tool):"](docs/design/20261027_02_RELAYED_REQUESTS_PLAN.md)

On the owner's instruction ("just replace <tool> with (tool) in the
document via python, on my instructions"), every `<tool>` in the plan's
front matter and body is replaced by `(tool)` in place, by a script, so
the document renders; GitHub hides `<tool>` as an HTML tag. This departs
from Rule 1.4 (the body is never rewritten) and Rule 1.3 (only `status` is
edited in place). The owner's words quoted in `sources` are changed the
same way. The four mentions in the 13:08 and 13:10 amendments that name
the old `<tool>` form, all in code spans, are left as written. No
amendment is added; this entry is the record.

## 2026-10-27 13:15 EDT — correction to the 13:12 EDT entry on plan 20261027_02's placeholder

Plan: [Requests relayed by a tool, marked "via (tool):"](docs/design/20261027_02_RELAYED_REQUESTS_PLAN.md)

The 13:12 EDT entry quotes the owner's instruction with the placeholder
written bare, outside a code span. GitHub and other HTML renderers take it
as an HTML tag and drop it, so in a rendered view that quote may read "just
replace with (tool)". The instruction was: "just replace `<tool>` with
`(tool)` in the document via python, on my instructions". The same entry
names "the 13:08 and 13:10 amendments"; the second is the 13:11 EDT
amendment.
