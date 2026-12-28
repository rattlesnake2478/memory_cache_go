# Implementation Plan: Remove Intermediate Conversions on Hot Paths

## Slice 1: Baseline profiles and allocation audit
**Goal:** Capture CPU/allocation baselines for RESP writer/reader, dispatch,
request conversion, and storage lookups; list concrete conversion sites.
**Files:** [MODIFY] docs — baseline profile notes and audit list; no production
code changes.
**Test contract:** Existing benchmarks and `-benchmem` results recorded per
package; reproducible profiling commands documented.
**Status:** PLANNED (not yet implemented)

## Slice 2: RESP writer/reader conversion removal
**Goal:** Replace formatted/allocating serialization and parsing conversions
with append/direct buffer operations preserving byte-exact encoding.
**Files:** [MODIFY] `internal/protocol/resp2/value.go` and `writer.go` — direct
byte encoding/append integer formatting, minimal writes within value; [MODIFY]
`internal/protocol/resp2/reader.go` if header/line conversions remain; [MODIFY]
`internal/protocol/resp2/writer_test.go` — no-alloc and byte-parity tests;
[MODIFY] `internal/protocol/resp2/bench_test.go` — benchmarks.
**Test contract:** Existing writer/reader/fuzz tests pass byte-identically;
new allocation tests show zero/targeted reductions; benchmark improvement/no
regression.
**Status:** PLANNED (not yet implemented)

## Slice 3: Dispatch, request conversion, and storage lookup audit
**Goal:** Remove transient uppercase/string/byte copies and intermediate slices
on dispatch and storage lookup paths while preserving copies at boundaries.
**Files:** [MODIFY] `internal/command/registry.go` — allocation-free
case-insensitive lookup preserving original unknown-command error; [MODIFY]
`internal/server/server.go` — optimize `toCommand` arg construction/lifetimes;
[MODIFY] `internal/storage/mapengine/map_engine.go` — zero-copy lookup
conversions where safe; [MODIFY] command/storage tests and benchmarks.
**Test contract:** Case-insensitivity, binary keys, unknown command errors,
defensive copies, fuzz/race tests all pass; dispatch/storage allocation
benchmarks show targeted reductions.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `cpu-allocation-profiling` for evidence and baseline captures.
- Existing RESP2/command/storage/server behavior and contracts.
- `resp-dispatch-optimization` may adjust value representation afterward;
  coordinate interfaces to avoid double rewrites.
- `reduce-response-writes` depends on writer encoding improvements.

## Verification
- `go test -race ./...` and `go vet ./...`.
- `go test -bench=. -benchmem` comparisons via `benchstat` for affected
  packages; no regression >10%; allocation tests pass.
- Fuzz tests (`FuzzReadValue`, storage sequence fuzz) pass.
- Shared Redis probe compatibility unchanged; byte-exact response tests pass.
