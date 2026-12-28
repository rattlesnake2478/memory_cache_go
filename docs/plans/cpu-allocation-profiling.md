# Implementation Plan: CPU and Allocation Profiling Support

## Slice 1: Benchmark profiling workflow and baseline capture
**Goal:** Document and verify CPU/allocation profile capture for parser,
command, storage, and server benchmarks; record baseline findings.
**Files:** [MODIFY] `README.md` or docs — profiling commands and interpretation;
[CREATE] optional `scripts/profile.sh` — helper wrapping `go test` profiling
and `go tool pprof` commands; profiles output outside tracked source.
**Test contract:** Running documented commands generates non-empty pprof files;
baseline hot spots recorded for each package; benchmark suite still passes.
**Status:** PLANNED (not yet implemented)

## Slice 2: Opt-in server CPU/heap profiling
**Goal:** Add disabled-by-default profiling configuration to capture CPU/heap
profiles from the running binary during traffic, with clean shutdown.
**Files:** [MODIFY] `cmd/memory-cache/main.go` — flags/config for CPU/heap
profile files and/or loopback pprof endpoint, validation/cleanup; [CREATE]
`cmd/memory-cache/profile_test.go` or helper tests if feasible — validation and
file creation smoke test; [MODIFY] docs — usage.
**Test contract:** Default startup unchanged; opt-in mode produces valid pprof
files or loopback endpoint; invalid paths/ports fail clearly; profiles stop and
close on shutdown.
**Status:** PLANNED (not yet implemented)

## Slice 3: Analysis notes feeding optimization plans
**Goal:** Summarize profiles into actionable optimization candidates and verify
workflow under `redis-benchmark`.
**Files:** [MODIFY] docs — baseline report with pprof top/list commands and
observations; no production code changes required.
**Test contract:** Manual verification with `redis-benchmark` plus CPU/heap
capture; documented findings reference code paths.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing benchmark suites and server/client tooling.
- Later optimization features (`reduce-intermediate-conversions`,
  `resp-dispatch-optimization`, `reduce-response-writes`) consume these
  profiles.
- `metrics-exposure` is separate and may expose runtime metrics later.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Documented profiling commands produce files parseable by `go tool pprof`.
- Default binary behavior/perf unchanged; no profiler endpoint open by default.
- `redis-cli`/`redis-benchmark` compatibility remains unchanged.
