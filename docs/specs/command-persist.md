# Spec: PERSIST Command

## Goal
Remove a key's TTL so a live expiring key becomes persistent, reporting whether
a TTL was actually removed.

## Scope
- Command name `PERSIST`, case-insensitive dispatch.
- Exactly one argument: key (binary-safe).
- Returns RESP integer `1` if a live expiring key had its TTL cleared, otherwise
  `0`.
- Missing key, already-persistent key, and logically expired key return `0`;
  expired key is lazily removed from storage.
- Wrong argument count returns the arity error.

## Non-goals
- Creating a key or setting a TTL (`EXPIRE` does that).
- Returning remaining TTL (`TTL` does that).
- `PERSIST` options or bulk variants.
- Active expiration reaper.

## Affected layers
- `internal/protocol/resp2` — integer reply encoding.
- `internal/command` — `registry.go` registers `PERSIST`; `handlers.go`
  `handlePersist` validates exactly one arg and converts `e.Persist` bool to
  integer 1/0.
- `internal/storage` — `Engine.Persist(key []byte) bool`.
- `internal/storage/mapengine` — `MapEngine.Persist` locks; missing → false;
  expired → delete and false; zero `expiresAt` → false; live expiring → clears
  `expiresAt` to zero and returns true.
- `internal/server` — dispatches over TCP and writes integer.

## Behavior contract
- `len(args) != 1` → `resp2.Error("ERR wrong number of arguments for 'persist' command")`;
  storage is not called.
- On valid key:
  - Calls `e.Persist(args[0])` once with exact key bytes.
  - Returns `resp2.Integer(1)` when `true`, `resp2.Integer(0)` when `false`.
  - Existing key with TTL → TTL removed; key becomes persistent; subsequent
    `TTL` returns `-1`; second `PERSIST` returns `0`.
  - Existing persistent key → `0`.
  - Missing key → `0`.
  - Expired key → `0` and storage deletes the stale entry.
- All key bytes passed unchanged.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced keys:

| Input | Shared Redis | This server |
| --- | --- | --- |
| `PERSIST key` where key has no TTL | `0` | `0` |
| `PERSIST key` after `EXPIRE key 100` | `1` | `1` |
| Second `PERSIST key` | `0` | `0` |
| `PERSIST missing` | `0` | `0` |
| `TTL key` after successful `PERSIST` | `-1` | `-1` |
| `PERSIST` on logically expired key | `0` | `0` (expired entry lazily deleted) |
| `PERSIST` no args / two args | `ERR wrong number of arguments for 'persist' command` | identical |

Probes match Redis behavior.

## Acceptance criteria
- `PERSIST` on a live key with TTL returns `1`, clears TTL, and `TTL` becomes
  `-1`.
- `PERSIST` on persistent/missing/expired key returns `0`.
- Expired key is removed from storage during `PERSIST` (contract test checks
  `TTLExpiredRemovesKey` equivalent via TTL; `PersistExpired` checks false).
- Wrong arg count returns exact error and does not call storage.
- Handler forwards exact key bytes; result converted to RESP integer.
- Works over TCP.

## Tests
- `internal/command/exists_persist_test.go`: `TestPersistResponse` (subtests
  `TTL removed`, `nothing removed`; verifies forwarding and integer reply),
  `TestPersistWrongArgs` (zero args, two args, storage not called).
- `internal/storage/storagetest/contract.go`: `PersistMissing`,
  `PersistPersistent`, `PersistRemovesTTL`, `PersistExpired`.
- `internal/server/server_test.go`: `TestExistsAndPersistOverWire`
  (persistent → 0, after EXPIRE → 1, TTL → -1, again → 0).
- `internal/storage/mapengine/map_engine_bench_test.go`: `BenchmarkPersist`.

## Assumptions
- README's `PERSIST key | 1 if TTL was removed, otherwise 0` matches code.
- README lists `PERSIST` as implemented; `ARCHITECTURE.md` is stale and claims
  it is not implemented.
