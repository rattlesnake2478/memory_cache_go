# Spec: DEL Command

## Goal
Remove one or more keys and return the number of keys removed.

## Scope
- Command name `DEL`, case-insensitive dispatch.
- One or more key arguments: `DEL key [key ...]`; binary-safe keys.
- Deletes all supplied keys that are physically present in storage.
- Returns RESP integer count of removed keys.
- Duplicate key arguments are counted once.
- Missing keys contribute zero and no error.
- Zero arguments returns the arity error.

## Non-goals
- `UNLINK` (asynchronous delete).
- Expiry-aware filtering of logically expired entries: mapengine counts a
  physically present expired entry as removed (see Redis compatibility).
- Returning per-key success/failure details.
- Deleting by pattern (`KEYS` + `DEL` is a client-side combination).
- `DEL` of non-string types (none exist) or `WRONGTYPE` errors.

## Affected layers
- `internal/protocol/resp2` — `Integer(n)` serializes `:<n>\r\n`.
- `internal/command` — `registry.go` registers `DEL`; `handlers.go` `handleDel`
  validates at least one argument and wraps `e.Del(args...)` in `resp2.Integer`.
- `internal/storage` — `Engine.Del(keys ...[]byte) int`.
- `internal/storage/mapengine` — `MapEngine.Del` locks, records map length
  before/after, deletes each key, returns difference.
- `internal/server` — dispatches multi-key `DEL` over TCP and writes integer.

## Behavior contract
- Dispatch is case-insensitive.
- `len(args) < 1` → `resp2.Error("ERR wrong number of arguments for 'del' command")`;
  connection remains open, no keys touched.
- On valid args:
  - Calls `e.Del(args...)` once with all key slices.
  - Returns `resp2.Integer(int64(deleted))`.
  - Keys that existed are removed; keys not passed remain.
  - If arguments contain duplicates, each unique key is removed once and
    counted once (`DEL k k` on existing `k` → `1`).
  - Missing keys do not error and are not counted (`DEL a b missing` where
    `a`,`b` exist → `2`).
  - `DEL` physically deletes regardless of TTL; no expiry check is performed.
    A key whose TTL elapsed but has not yet been lazily removed is physically
    deleted and counted.
- Storage locking: whole batch is executed under one write lock; `before - after`
  gives unique removed count.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced keys:

| Input | Shared Redis | This server |
| --- | --- | --- |
| `DEL a b missing` (a,b exist) | `2` | `2` |
| `DEL missing` | `0` | `0` |
| `DEL dup dup` (dup exists) | `1` | `1` |
| `DEL` no args | `ERR wrong number of arguments for 'del' command` | identical |
| `DEL` key after `PEXPIRE 1` + 100ms sleep | `0` (Redis lazily expires on access) | `1` (physical presence counted; no expiry check in `Del`) |
| `DEL` with binary keys | works | works |

The expired-key row is a known difference caused by lazy expiration and
`Del`'s physical-count implementation; it is documented in `ARCHITECTURE.md`
as well.

## Acceptance criteria
- `DEL` with one existing key returns `1`; second `DEL` returns `0`.
- `DEL` with multiple keys deletes present ones, leaves others, and returns
  exact existing count.
- Duplicate keys are counted once.
- `DEL` with no arguments returns exact arity error and leaves storage untouched.
- `DEL` is case-insensitive and works over TCP.
- Keys are binary-safe.
- Storage contract tests pass including `Del`, `DelMissing`, `DelMultiple`,
  `DelDuplicateKeys`, `DelNoKeys`.

## Tests
- `internal/command/registry_test.go`: `TestDelWrongArgs`, `TestDel`,
  `TestDelMultipleKeys`, `TestDelDuplicateKeysCountedOnce`,
  `TestCommandCaseInsensitive` (shared dispatch coverage).
- `internal/storage/storagetest/contract.go`: `Del`, `DelMissing`,
  `DelMultiple`, `DelDuplicateKeys`, `DelNoKeys`, `Len`.
- `internal/storage/mapengine/map_engine_fuzz_test.go`:
  `FuzzOperationsSequence` (case 1 verifies `Del` existing returns 1 and removes
  key; case 3 verifies deleting missing key does not corrupt other key).
- `internal/server/server_test.go`: `TestDel`, `TestDelMultipleOverWire`,
  `TestPipelinedCommands` (indirect).
- `internal/command/bench_test.go`: `BenchmarkDispatchDelMissing`.
- `internal/storage/mapengine/map_engine_bench_test.go`: `BenchmarkDel`,
  `BenchmarkMixedParallel`.

## Assumptions
- Counting/deleting physically present expired keys is accepted current
  behavior (it differs from Redis's lazy-expiry-aware `DEL`).
- `DEL` with no keys is rejected at the command layer even though the storage
  interface allows `Del()` with zero keys (contract test `DelNoKeys`).
- README's `DEL key [key ...] | Number of removed keys` matches the normal
  (non-expired) behavior; README does not mention the expired-entry nuance.
