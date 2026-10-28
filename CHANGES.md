## 2026-10-28 19:43 EDT — tpt's read-only side is built first; the write side waits

Plan: [tpt queries, listing, reading and checking planning documents without changing them](docs/design/20261027_02_TPT_QUERY_PLAN.md),
[tpt transactions, writing new plans, amendments, status changes and CHANGES.md entries as the rules allow](docs/design/20261027_03_TPT_TRANSACTIONS_PLAN.md)

- Plan 01 is superseded before implementation and split in two, on the
  owner's approval (2026-10-28).
- Plan 02, the query side, is implemented now, step by step, one commit
  per step. `-C` works as it does in git (its 19:42 EDT amendment).
- Plan 03, the write side, stays `Draft`: nothing in it is built until the
  owner moves it to implementation.
