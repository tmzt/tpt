package main

// jsonHelp describes every --json shape (plan 20261027_02, decision 12).
// Each command's --help names its shape.
const jsonHelp = `Every --json output is one JSON object on stdout with "schema": 1,
snake_case fields, null for absent values and never null for lists.
"schema" is bumped only when a shape changes in a way that is not additive.

error (any command, with the exit code)
  {"schema": 1, "error": {"code": "NO_MATCH", "message": "...",
   "candidates": ["docs/design/..."]}}
  codes: USAGE, UNKNOWN_COMMAND, NO_MATCH, AMBIGUOUS, PARSE,
  NO_WORK_TREE, ENVIRONMENT

plan (an item of plans list, and "plan" in plans show)
  {"file": "docs/design/20261027_05_PLANNING_FOLLOWUPS_PLAN.md",
   "base": "20261027_05_PLANNING_FOLLOWUPS_PLAN",
   "date_from_name": "2026-10-27", "nn": 5,
   "name": "PLANNING_FOLLOWUPS_PLAN", "kind": "plan" | "spec",
   "title": "...", "date": "2026-10-27",
   "status": "Retired (by 20261022_01_X_PLAN)", "status_base": "Retired",
   "status_by": {"ref": "20261022_01_X_PLAN",
                 "file": "docs/design/20261022_01_X_PLAN.md",
                 "external": false, "exists": true} | null,
   "covers": [], "sources": [], "related": [], "living_sections": [],
   "extra": {"<unknown key>": "..." | []},
   "headings": [{"line": 58, "text": "1. Goal"}],      (show only)
   "body": "..." | null,                (show only; text with --body)
   "amendments": [{"index": 1, "line": 190,
     "timestamp": "2026-10-27 12:33 EDT",
     "time": "2026-10-27T12:33:00-04:00" | null,    (null: unknown zone)
     "subject": "...", "living_section": "L3" | null,
     "body": "..." | null}],                         (text with --body)
   "last_amendment": "2026-10-27 12:37 EDT" | null,
   "readme": {"row": 37, "status": "Draft", "decision": "..."} | null,
   "parents": [{"file": "docs/design/...",
                "relation": "superseded-by" | "retired-by" | "consolidated-by"
                          | "consolidated-part-by"}],
   "children": [{"file": "docs/design/...",
                 "relation": "supersedes" | "retires" | "consolidates"
                           | "consolidates-part"}],
   "error": {"code": "FM_PARSE", "line": 4, "message": "..."} | null}
  status_by.file is relative to the root, starting ../ when external.

plans list
  {"schema": 1, "root": "/abs/root", "today": "2026-10-27",
   "plans": [<plan>, ...]}
plans show
  {"schema": 1, "plan": <plan>}
plans times
  {"schema": 1, "file": "docs/design/...", "date": "2026-10-27",
   "times": [{"index": 1, "line": 190, "timestamp": "2026-10-27 12:33 EDT",
              "subject": "..."}]}

changes list
  {"schema": 1, "entries": [{"line": 12, "timestamp": "2026-10-27 12:56 EDT",
   "time": "2026-10-27T12:56:00-04:00" | null, "subject": "...",
   "plans": ["docs/design/..."]}]}

check, check-agents (exit 1 when "errors" is not 0, or with --strict
  "warnings"; "ok" is false exactly then)
  {"schema": 1, "ok": true, "errors": 0, "warnings": 0,
   "problems": [{"code": "README_STATUS", "severity": "error" | "warning",
                 "file": "README.md", "line": 37 | null, "message": "..."}],
   "sections": [{"heading": "## CRITICAL RULE 0: ...",
                 "state": "same" | "differs" | "missing",
                 "diff": "..." | null}]}          (sections: check-agents only)

plans tree (plan 20261113_01)
  {"schema": 1, "root": "/abs/root", "roots": [<node>, ...]}
  node: {"file": "docs/design/...", "base": "...", "title": "..." | null,
         "status": "..." | null, "status_base": "..." | null,
         "relation": "supersedes" | "retires" | "consolidates"
                   | "consolidates-part" | null,      (null on a root)
         "external": false, "missing": false,
         "shown_above": false, "cycle": false, "children": [<node>, ...]}
  With --invert, relation is "superseded-by", "retired-by",
  "consolidated-by" or "consolidated-part-by", and children are the plans
  that replaced or gathered the node. A node shown above, or closing a
  cycle, has no children.

version
  {"schema": 1, "version": "(devel)", "revision": "<hash>" | null,
   "modified": false}
`
