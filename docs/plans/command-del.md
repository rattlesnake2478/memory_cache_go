# Implementation Plan: DEL Command

## Slice 1: Single-key DEL handler and storage delete
**Goal:** Support `DEL key`, return `1` when removed and `0` when absent, and
reject zero arguments.
**Files:** [CREATE] `internal/storage/mapengine/map_engine.go` — `Del` deleting
key and reporting count; [CREATE] `internal/command/handlers.go` — `handleDel`
calling `Engine.Del`; [CREATE] `internal/command/registry.go` — register `DEL`;
[CREATE] `internal/command/registry_test.go` — `TestDel`,
`TestDelWrongArgs`.
**Test contract:** `TestDel` returns 1 then 0; `TestDelWrongArgs` returns exact
arity error; direct storage delete covered by initial map engine tests.
**Status:** DONE (already implemented)

## Slice 2: Multi-key and duplicate semantics
**Goal:** Accept one or more keys, delete all present ones in one lock, count
unique removed keys, and count duplicates once.
**Files:** [MODIFY] `internal/storage/engine.go` — `Del(keys ...[]byte) int`;
[MODIFY] `internal/storage/mapengine/map_engine.go` — before/after map length
counting across keys; [MODIFY] `internal/command/handlers.go` — require at least
one arg, pass `args...`; [MODIFY]
`internal/command/registry_test.go` — `TestDelMultipleKeys`,
`TestDelDuplicateKeysCountedOnce`; [MODIFY]
`internal/storage/storagetest/contract.go` — `Del`, `DelMissing`, `DelMultiple`,
`DelDuplicateKeys`, `DelNoKeys`; [MODIFY]
`internal/storage/mapengine/map_engine_fuzz_test.go` — `FuzzOperationsSequence`
DEL cases.
**Test contract:** Multi-key and duplicate contract/registry tests pass; fuzz
DEL cases pass.
**Status:** DONE (already implemented)

## Slice 3: Wire coverage and benchmarks
**Goal:** Verify multi-key DEL over TCP and measure missing-key batch dispatch.
**Files:** [MODIFY] `internal/server/server_test.go` — `TestDel`,
`TestDelMultipleOverWire`; [MODIFY]
`internal/command/bench_test.go` — `BenchmarkDispatchDelMissing`; [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — `BenchmarkDel`,
`BenchmarkMixedParallel`.
**Test contract:** Wire tests pass; benchmarks execute.
**Status:** DONE (already implemented)

## Dependencies
- Slice 1 depends on `resp2-protocol` (`Integer`, `Error`) and
  `storage-engine` Slice 1.
- Slice 2 extends Slice 1 and `storage-engine` slice 3 ([]byte keys) /
  contract suite.
- Slice 3 depends on `tcp-server` and slices 1–2.

## Verification
- `go test -race ./...` passes.
- `go vet ./...` passes.
- Shared Redis probes: `DEL a b missing` → `2`, missing → `0`, duplicate → `1`,
  arity error matches; probe keys removed. Observed difference: Redis returns `0`
  for logically expired key while MapEngine counts physical presence and returns
  `1`; documented in spec.
- Command/storage benchmarks run with `-benchmem`.
