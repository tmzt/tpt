# testdata

Sample projects for `tpt`'s tests. Those copied from a repository were
copied with `git archive` and are never edited. Tests copy them to a temporary directory and add a `.git` folder to
each, so each is a work tree of its own.

| Folder | Copied from | Commit | Files |
| --- | --- | --- | --- |
| `libmorph/` | `~/src/libmorph` (`github.com/tmzt/libmorph`, Apache-2.0) | `cccb11f` | 29 of `docs/design/`'s 41 plans: those naming no private project |
| `rules/` | `~/src/rules` | `b5adcca` | `docs/design/`, `README.md`, `CHANGES.md`, `AGENTS.md`, `rules/CRITICAL_RULES.md` |
| `tpt/` | this repository | `f23d5e3` | `docs/design/`, `README.md`, `CHANGES.md` |
| `sample/` | made up for tpt's tests | — | `docs/design/`, `README.md`, `CHANGES.md` |
| `tree/` | written for `tpt plans tree`'s tests | — | `docs/design/` only |

`libmorph/` is real plans, kept under libmorph's licence, Apache-2.0. It
has no README or `CHANGES.md`: libmorph's name private projects, as do
the 12 plans left out. One plan,
`20261014_05_APP_LIMITS_REQUEST_PLAN.md`, has a nested list, outside the
front matter tpt reads, and its parse error is tested.

`sample/` is a made-up project: plans at every status, a living section,
front matter in each form tpt reads, and three mistakes kept on purpose
for `tpt check`'s golden file (a README title differing from its plan's,
two `CHANGES.md` entries out of order).

`rules/` and `tpt/` sit side by side, as `~/src/rules` and `~/src/tpt`
do, so that the rules plan superseded by
`../tpt/docs/design/20261027_01_TPT_PLAN.md` resolves.

`tree/` is a made-up project with every link `tpt plans tree` shows: each
relation, a plan gathered in part by two plans (`(*)`), a parent in the
`tpt/` sample beside it (`(external)`), a list entry naming no file
(`(missing)`), a cycle and a status that is not valid. It has no README,
and `tpt check` reports its errors on purpose.

To check the front matter of every project on this machine, which the
samples cannot cover, run `TPT_CORPUS=~/src go test ./cmd/tpt -run Corpus -v`.

`golden/` holds the expected `--json` output; regenerate it with
`go test ./cmd/tpt -run Golden -update`.
