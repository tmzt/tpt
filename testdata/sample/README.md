# sample

A made-up project for tpt's tests. Its plans, README and `CHANGES.md`
follow the rules' layout, with three mistakes kept on purpose: the title
in the voice summaries row differs from its plan's, and two `CHANGES.md`
entries are out of order.

## Architectural decisions

| Document | Date | Status | Decision |
| --- | --- | --- | --- |
| [Voice names](docs/design/20261020_01_VOICE_NAMES_PLAN.md) | 2026-10-20 | Implemented | Names speakers aloud. |
| [The sample app](docs/design/20261021_01_SAMPLE_SPEC.md) | 2026-10-21 | Draft | What the sample is. |
| [A first store](docs/design/20261022_01_FIRST_STORE_PLAN.md) | 2026-10-22 | Superseded (by [Store](docs/design/20261022_02_STORE_PLAN.md)) | Replaced by the store plan before implementation. |
| [Store](docs/design/20261022_02_STORE_PLAN.md) | 2026-10-22 | In implementation | One settings file; a living section of known settings. |
| [Old sync](docs/design/20261024_01_OLD_SYNC_PLAN.md) | 2026-10-24 | Retired (by [Sync](docs/design/20261025_01_SYNC_PLAN.md)) | Removed by the sync plan. |
| [Sync](docs/design/20261025_01_SYNC_PLAN.md) | 2026-10-25 | Implemented | Syncs settings one at a time. |
| [Parts](docs/design/20261025_02_PARTS_PLAN.md) | 2026-10-25 | Consolidated (by [Voice summaries](docs/design/20261027_05_VOICE_SUMMARIES_PLAN.md)) | Step 1 done; the rest gathered into voice summaries. |
| [Paused work](docs/design/20261026_07_PAUSED_PLAN.md) | 2026-10-26 | Hold | Waits for the owner. |
| [Spoken summaries of each speaker](docs/design/20261027_05_VOICE_SUMMARIES_PLAN.md) | 2026-10-27 | Draft | Gathers the parts plan's open steps. |
