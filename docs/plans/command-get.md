# Implementation Plan: GET Command

## Slice 1: GET handler and registry dispatch
**Goal:** Register `GET` case-insensitively and return stored bulk string, nil
bulk on missing key, or arity error for wrong argument count.
**Files:** [CREATE] `internal/command/registry.go` — `Handler`, `Registry`,
`New` wiring handlers, `Dispatch` upper-casing and unknown-command error;
[CREATE] `internal/command/handlers.go` — `handleGet` using `Engine.Get`;
[CREATE] `internal/command/registry_test.go` — set/get, missing nil bulk,
wrong args, case-insensitivity.
**Test contract:** `TestSetThenGet`, `TestGetMissingReturnsNilBulk`,
`TestGetWrongArgs`, `TestCommandCaseInsensitive`.
**Status:** DONE (already implemented)

## Slice 2: Storage expiry/copy integration
**Goal:** Ensure GET lazily removes expired entries and returns defensive copies
so callers cannot mutate stored values.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine.go` — Get TTL check
and copy (storage plan); [MODIFY]
`internal/storage/storagetest/contract.go` — `GetMissing`, `SetGet`,
`SetEmptyValue`, `BinaryKey`, `GetCopiesOutput`,
`ExpireThenGetAfterDeadline`; [MODIFY] `internal/command/registry_test.go` —
empty value and failed-EXPIRE preservation assertions.
**Test contract:** Contract GET cases, `TestSetEmptyValue` (empty bulk not nil),
`TestExpireInvalidInteger` (key survives failed EXPIRE).
**Status:** DONE (already implemented)

## Slice 3: Wire coverage and benchmarks
**Goal:** Verify GET over real TCP and measure hit/miss dispatch.
**Files:** [CREATE] `internal/server/server_test.go` — `TestSetGetRoundTrip`,
`TestGetMissing`, plus command flow coverage; [CREATE]
`internal/command/bench_test.go` — `BenchmarkDispatchGetHit`,
`BenchmarkDispatchGetMiss`; [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — `BenchmarkGet`,
`BenchmarkGetMissing`, `BenchmarkGetExpired`, `BenchmarkGetParallel`.
**Test contract:** Server round-trip tests pass; benchmarks run with `-benchmem`.
**Status:** DONE (already implemented)

## Dependencies
- Slice 1 depends on `resp2-protocol` (`BulkString`, `Error`) and
  `storage-engine` `Engine.Get`.
- Slice 2 depends on `storage-engine` slices 1–3.
- Slice 3 depends on `tcp-server` listener/dispatch and slices 1–2.

## Verification
- `go test -race ./...` passes.
- `go vet ./...` passes.
- `redis-cli -h redis` probes with namespaced keys: GET existing `v`, GET
  missing nil, GET empty bulk, wrong arity error message identical; probe keys
  deleted afterwards.
- `go test -run '^$' -bench='BenchmarkDispatchGet' -benchmem ./internal/command`
  runs hit/miss benchmarks.
