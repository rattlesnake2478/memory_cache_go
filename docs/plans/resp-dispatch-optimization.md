# Implementation Plan: RESP Value Representation and Command Dispatch Optimization

## Slice 1: Baseline and representation experiments
**Goal:** Capture CPU/allocation baselines for RESP values, parsing, and
dispatch; evaluate allocation sources and prototype representation options.
**Files:** [MODIFY] docs/profile notes if needed; [CREATE] benchmark files or
sub-benchmarks under `internal/protocol/resp2` and `internal/command` if missing.
**Test contract:** Reproducible baseline benchmarks recorded; benchmark suite
covers common simple/error/integer/bulk/array responses and command dispatch.
**Status:** PLANNED (not yet implemented)

## Slice 2: RESP value/writer implementation optimization
**Goal:** Implement chosen compact representation/writer path reducing boxing
and temporary allocations while preserving exact RESP bytes and APIs.
**Files:** [MODIFY] `internal/protocol/resp2/value.go`, `writer.go` — value
representation/serialization changes; [MODIFY] `writer_test.go` — byte parity
and alloc tests; [MODIFY] `bench_test.go` — before/after benchmarks; call-site
updates in command/server if interfaces change.
**Test contract:** Existing writer/reader/fuzz tests pass byte-identically;
allocation count tests improve; benchmark gate satisfied.
**Status:** PLANNED (not yet implemented)

## Slice 3: Dispatch lookup optimization
**Goal:** Optimize case-insensitive command dispatch and integrate metadata/
arity validation with minimal allocation and no behavior change.
**Files:** [MODIFY] `internal/command/registry.go` — dispatch lookup/prepared
tables; [MODIFY] `internal/command/registry_test.go` — parity tests; [MODIFY]
`internal/command/bench_test.go` — dispatch benchmarks; [MODIFY]
`internal/server/server.go` if request conversion integrates.
**Test contract:** All command behavior/error tests pass; unknown/mixed-case
paths identical; dispatch allocation tests and benchmarks improve with no
regression.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `cpu-allocation-profiling` for baselines.
- `reduce-intermediate-conversions` overlaps writer/dispatch conversion work;
  sequence them to avoid conflicting edits.
- `command-metadata` provides metadata structure for dispatch validation.
- `buffer-writer`/`reduce-response-writes` integrate downstream.

## Verification
- `go test -race ./...` and `go vet ./...`.
- `benchstat` comparisons show no >10% regression and measurable targeted gains.
- Fuzz round-trip and server concurrent client tests pass.
- Shared Redis probes confirm unchanged RESP responses and errors.
