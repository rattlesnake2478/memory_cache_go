# Implementation Plan: Command Metadata

## Slice 1: Metadata model and registry table
**Goal:** Define command metadata (name, arity rule, read/write flags, options)
and build a complete registry table for all registered commands.
**Files:** [CREATE] `internal/command/metadata.go` — metadata structs, arity
rule types, option declarations, validation helpers; [MODIFY]
`internal/command/registry.go` — store metadata with handlers, add lookup and
completeness accessors.
**Test contract:** Unit tests assert every registered handler has metadata,
case-insensitive lookup works, read/write flags and option lists match expected
table, and custom validators cover variable/even-arity commands.
**Status:** PLANNED (not yet implemented)

## Slice 2: Metadata-driven arity validation with exact errors
**Goal:** Route dispatch arity validation through metadata while preserving
each command's exact error message and handler behavior.
**Files:** [MODIFY] `internal/command/registry.go` — validate args before
handler call using metadata, leaving custom validators for special cases;
[MODIFY] `internal/command/handlers.go` — remove duplicated count checks only
where metadata produces identical errors; [MODIFY]
`internal/command/registry_test.go` — parity tests against existing arity
expectations; [MODIFY] `internal/command/bench_test.go` — dispatch benchmark.
**Test contract:** All existing wrong-arity tests pass byte-identically;
unknown command/case-insensitive tests unchanged; dispatch benchmark shows no
>10% regression and no unexpected allocations.
**Status:** PLANNED (not yet implemented)

## Slice 3: Integration with option-bearing and future commands
**Goal:** Populate option/read-write metadata for SET/GETEX and ensure future
planned commands register metadata by construction.
**Files:** [MODIFY] `internal/command/metadata.go` — option metadata entries;
[MODIFY] `internal/command/registry.go` — registration helper requiring
metadata; [MODIFY] command tests for SET/GETEX (when present) and server
compatibility tests.
**Test contract:** Option metadata matches accepted tokens; wire behavior
unchanged; registry construction fails tests when metadata is missing.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing command registry/handlers.
- `set-options` and `getdel-getex-commands` for real option-bearing commands
  (can be populated after those land; metadata scaffolding is independent).
- Metrics/persistence plans may consume read/write metadata later.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Run existing command arity and server error tests to confirm identical error
  bytes.
- Compare `BenchmarkDispatch*` before/after with benchstat; require no >10%
  regression.
- Shared Redis probes confirm existing arity/unknown-command compatibility is
  unchanged.
