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

version
  {"schema": 1, "version": "(devel)", "revision": "<hash>" | null,
   "modified": false}
`
