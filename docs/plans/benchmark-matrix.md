# Implementation Plan: Benchmark Matrix with Pipelines and Key/Value Sizes

## Slice 1: Benchmark matrix runner and cleanup
**Goal:** Add a script/tool that starts the server on an isolated port, runs
redis-benchmark SET/GET across P1/P16 and value sizes, measures key sizes with a
documented client, and always cleans up processes/keys.
**Files:** [CREATE] `scripts/bench_matrix.sh` (or Go cmd/tool) — configurable
matrix runner, argument validation, server lifecycle, result formatting;
[CREATE] optional helper benchmark client for key-size dimension.
**Test contract:** Script syntax check and bounded dry-run/small `-n` run
succeed; missing tool/port failure exits non-zero with cleanup; no leftover
listener/process/keys.
**Status:** PLANNED (not yet implemented)

## Slice 2: Baseline matrix run and result documentation
**Goal:** Execute full documented matrix against current server, record results
with environment/methodology notes, and compare P1 vs P16 and size trends.
**Files:** [MODIFY] `README.md`/docs — benchmark methodology, commands, result
tables, expected CONFIG warning, machine-specific caveat; [CREATE] report
artifact if used.
**Test contract:** Complete, plausible results table produced; methodology
reproducible; no absolute thresholds asserted in tests.
**Status:** PLANNED (not yet implemented)

## Slice 3: Integration with optimization workflow
**Goal:** Make matrix easy to reuse before/after optimization features and
document how to compare results.
**Files:** [MODIFY] runner/docs — options for output CSV/markdown or tags;
cross-reference profiling workflow.
**Test contract:** Repeated run produces consistent structure; reviewer can
compare optimization runs; cleanup verified.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing binary flags/commands and README performance section.
- Runs independently of server feature plans; useful after
  `buffered-writer`/`reduce-response-writes`/optimizations.
- No dependency on shared Redis mutation; shared Redis probes remain isolated.

## Verification
- Shell/script lint/syntax and small matrix run.
- Cleanup checks: no server process/port, `KEYS` namespace empty.
- `go test -race ./...` and `go vet ./...` unaffected.
- Results documented with machine context; no production behavior changes.
