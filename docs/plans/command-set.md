# Implementation Plan: SET Command

## Slice 1: SET handler and registration
**Goal:** Register `SET` case-insensitively, validate exactly two arguments,
store value, and reply `+OK`.
**Files:** [CREATE] `internal/command/registry.go` — register `SET`
handler; [CREATE] `internal/command/handlers.go` — `handleSet` enforcing
`len(args) == 2`, calling `e.Set`, returning `SimpleString("OK")`;
[CREATE] `internal/command/registry_test.go` — `TestSetThenGet`,
`TestSetWrongArgs`, `TestSetEmptyValue`.
**Test contract:** `TestSetThenGet` returns `+OK` then bulk value;
`TestSetWrongArgs` exact arity error; `TestSetEmptyValue` empty value round-trip.
**Status:** DONE (already implemented)

## Slice 2: Overwrite semantics, TTL clearing, and defensive copies
**Goal:** Guarantee `SET` replaces prior value, clears TTL, and copies key/value
inputs so caller mutation cannot affect storage.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine.go` — copy value,
store via string key copy, write `entry{value: cValue}` with zero `expiresAt`;
[MODIFY] `internal/storage/storagetest/contract.go` — `SetGet`,
`SetOverwrite`, `SetEmptyValue`, `SetClearsTTL`, `SetCopiesInput`,
`SetCopiesKey`, `Len`; [MODIFY]
`internal/storage/mapengine/map_engine_fuzz_test.go` — `FuzzSetGetInvariant`,
`FuzzSetCopiesInput`, `FuzzOperationsSequence`.
**Test contract:** All SET contract cases pass, especially `SetClearsTTL`
(`TTL` state becomes `ExpiryPersistent` after overwrite) and copy tests.
**Status:** DONE (already implemented)

## Slice 3: Wire behavior and benchmarks
**Goal:** Verify SET over TCP/pipelining/concurrency and measure dispatch cost.
**Files:** [MODIFY] `internal/server/server_test.go` — `TestSetGetRoundTrip`,
`TestDelMultipleOverWire`, `TestPipelinedCommands`,
`TestConcurrentClients`, `TestExistsAndPersistOverWire`; [MODIFY]
`internal/command/bench_test.go` — `BenchmarkDispatchSet`; [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — `BenchmarkSet`,
`BenchmarkSetParallelDifferentKeys`, `BenchmarkSetParallelSameKey`.
**Test contract:** Wire tests pass; benchmarks execute.
**Status:** DONE (already implemented)

## Dependencies
- Slice 1 depends on `resp2-protocol` (`SimpleString`, `Error`) and
  `storage-engine` `Engine.Set`.
- Slice 2 depends on `storage-engine` slice 3 defensive-copy and TTL model.
- Slice 3 depends on `tcp-server` dispatch and prior slices.

## Verification
- `go test -race ./...` passes.
- `go vet ./...` passes.
- Shared Redis probes: `SET k v` → OK; overwrite clears TTL (`TTL` → `-1`);
  empty value allowed; wrong arity error matches. Probe keys removed.
- README `redis-benchmark -t set,get` results recorded (SET ~96k req/s single,
  ~440k pipelined on referenced machine; pipelining supported by server loop).
