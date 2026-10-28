# testdata

Sample projects for `tpt`'s tests, copied with `git archive` and never
edited. Tests copy them to a temporary directory and add a `.git` folder to
each, so each is a work tree of its own.

| Folder | Copied from | Commit | Files |
| --- | --- | --- | --- |
| `flankr/` | `~/src/flankr` | `062c15f` | `docs/design/`, `README.md`, `CHANGES.md` |
| `rules/` | `~/src/rules` | `b5adcca` | `docs/design/`, `README.md`, `CHANGES.md`, `AGENTS.md`, `rules/CRITICAL_RULES.md` |
| `tpt/` | this repository | `f23d5e3` | `docs/design/`, `README.md`, `CHANGES.md` |

`rules/` and `tpt/` sit side by side, as `~/src/rules` and `~/src/tpt`
do, so that the rules plan superseded by
`../tpt/docs/design/20261027_01_TPT_PLAN.md` resolves.

`golden/` holds the expected `--json` output; regenerate it with
`go test ./cmd/tpt -run Golden -update`.
