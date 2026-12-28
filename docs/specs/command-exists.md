# Spec: EXISTS Command

## Goal
Count how many of the supplied keys currently exist (are live), counting repeated
arguments each time.

## Scope
- Command name `EXISTS`, case-insensitive dispatch.
- One or more key arguments: `EXISTS key [key ...]`; binary-safe keys.
- Returns RESP integer count of live key occurrences.
- Duplicate live keys are counted for each occurrence.
- Missing and expired keys are not counted; expired entries are lazily removed.
- Zero arguments returns the arity error.

## Non-goals
- Returning per-key booleans or matching keys by pattern (`KEYS` is separate).
- Counting unique keys only (Redis and this implementation count repetitions).
- Typed existence (all values are byte strings).
- Active TTL reaper; expiration cleanup is lazy during `Exists`.

## Affected layers
- `internal/protocol/resp2` — integer reply formatting.
- `internal/command` — `registry.go` registers `EXISTS`; `handlers.go`
  `handleExists` validates at least one arg and wraps `e.Exists(args...)`.
- `internal/storage` — `Engine.Exists(keys ...[]byte) int`.
- `internal/storage/mapengine` — `MapEngine.Exists` holds write lock, loops over
  keys, deletes expired entries it encounters, skips missing/expired keys,
  increments count per live occurrence.
- `internal/server` — dispatches over TCP and writes integer response.

## Behavior contract
- Dispatch is case-insensitive.
- `len(args) < 1` → `resp2.Error("ERR wrong number of arguments for 'exists' command")`;
  `Engine.Exists` is not called (verified by stub test `existsCalls == 0`).
- On valid args:
  - Calls `e.Exists(args...)` once with original argument order/content.
  - Returns `resp2.Integer(int64(count))`.
  - For each argument occurrence:
    - Key absent → skipped.
    - Key present and persistent → counted.
    - Key present, expiring, not yet expired → counted.
    - Key present but TTL elapsed → deleted lazily from map and skipped.
  - Repeating a live key in arguments increments count for each occurrence
    (`EXISTS a missing a b` where `a`,`b` live → `3`).
  - Repeating a missing key contributes `0` for each occurrence.
- Binary keys are passed through unchanged.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced keys:

| Input | Shared Redis | This server |
| --- | --- | --- |
| `EXISTS a missing a b` (a,b exist) | `3` | `3` |
| `EXISTS missing missing` | `0` | `0` |
| `EXISTS` no args | `ERR wrong number of arguments for 'exists' command` | identical |
| `EXISTS` expired key (`PEXPIRE 1` + sleep) | `0` | `0`, and entry is lazily deleted |

Observed behavior matches Redis for these probes.

## Acceptance criteria
- Handler forwards all arguments unchanged to `Engine.Exists`, including
  duplicates and binary bytes.
- Handler converts result to RESP integer.
- Zero arguments returns exact arity error and does not call storage.
- Storage counts live duplicates per occurrence; excludes and deletes expired
  entries; binary keys work.
- `go test -race ./...` passes with concurrency tests.

## Tests
- `internal/command/exists_persist_test.go`: `TestExistsResponse` (stub checks
  forwarding, duplicate/binary args, and integer 2), `TestExistsWrongArgs`
  (message and no storage call).
- `internal/storage/storagetest/contract.go`: `ExistsMissing`,
  `ExistsCountsLiveKeys`, `ExistsExcludesExpired`.
- `internal/server/server_test.go`: `TestExistsAndPersistOverWire`
  (`EXISTS a missing a b` → `3`).
- `internal/storage/mapengine/map_engine_bench_test.go`: `BenchmarkExists`.

## Assumptions
- `Exists` holding the write lock (because it may delete expired entries) is
  intentional and accepted; read concurrency is sacrificed for lazy cleanup.
- README's `EXISTS key [key ...] | Number of live keys, counting repeated
  arguments` matches the implementation.
- README lists `EXISTS` under implemented commands; `ARCHITECTURE.md` is stale
  and claims it is not implemented.
