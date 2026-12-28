# Spec: TTL Command

## Goal
Report the remaining time-to-live of a key in whole seconds, or the Redis
sentinel values for missing/expired (`-2`) and persistent (`-1`) keys.

## Scope
- Command name `TTL`, case-insensitive dispatch.
- Exactly one argument: key (binary-safe).
- Storage returns `(remaining time.Duration, ExpiryState)`; handler maps:
  - `ExpiryMissing` → integer `-2`.
  - `ExpiryPersistent` → integer `-1`.
  - `ExpiryExpiring` → integer `remaining / time.Second` (truncates toward
    zero; sub-second remainder is discarded; under one second returns `0`).
- Missing or logically expired key returns `-2`; expired entries are lazily
  removed by storage.
- Key with no TTL returns `-1`.
- Wrong argument count returns the arity error.

## Non-goals
- Millisecond precision (`PTTL` not implemented).
- Absolute expiration timestamps (`EXPIREAT`/`PEXPIREAT`).
- Setting/clearing TTL (`EXPIRE`/`PERSIST` are separate commands).
- Active TTL reaper; expiration is evaluated at read time.
- Returning fractional seconds or rounding up.

## Affected layers
- `internal/protocol/resp2` — integer reply serialization.
- `internal/command` — `registry.go` registers `TTL`; `handlers.go`
  `handleTTL` validates arity, calls `e.Ttl`, switches on `storage.ExpiryState`,
  divides remaining duration by `time.Second`.
- `internal/storage` — `ExpiryState` enum and
  `Engine.Ttl(key []byte) (time.Duration, ExpiryState)`.
- `internal/storage/mapengine` — `MapEngine.Ttl` locks, handles missing,
  persistent, expired (deletes, returns `ExpiryMissing`), and live expiring
  (`expiresAt.Sub(now)`).
- `internal/server` — dispatches over TCP and writes integer reply.

## Behavior contract
- `len(args) != 1` → `resp2.Error("ERR wrong number of arguments for 'ttl' command")`;
  both zero args and multiple args return this error (stub test verifies).
- On valid key:
  - Calls `e.Ttl(args[0])` once.
  - `storage.ExpiryMissing` → `resp2.Integer(-2)`.
  - `storage.ExpiryPersistent` → `resp2.Integer(-1)`.
  - `storage.ExpiryExpiring` → `resp2.Integer(int64(remaining / time.Second))`.
  - `remaining` is positive for live keys; `1500ms` → `1`, `500ms` → `0`.
- Storage behavior:
  - Missing key → `(0, ExpiryMissing)`.
  - Persistent entry (`expiresAt.IsZero()`) → `(0, ExpiryPersistent)`.
  - Expired (`now.After(expiresAt)`) → deletes entry, `(0, ExpiryMissing)`.
  - Live expiring → `(expiresAt.Sub(now), ExpiryExpiring)`.
- Command layer does not round; division truncates.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced keys:

| Input | Shared Redis | This server |
| --- | --- | --- |
| `TTL missing` | `-2` | `-2` |
| `SET key v` then `TTL key` | `-1` | `-1` |
| `EXPIRE key 10` then `TTL key` | integer seconds remaining | integer seconds remaining (test accepts `9` or `10`) |
| `PEXPIRE key 1500` then `TTL key` | `1` (truncates) | `1` (1500ms / 1s truncates) |
| `PEXPIRE key 500` then `TTL key` | `0` | `0` |
| `TTL` on expired key after deadline | `-2` | `-2` and stale entry removed |
| `TTL` wrong arg count (0 or 2) | `ERR wrong number of arguments for 'ttl' command` | identical |

Observed behavior matches Redis, including truncation and negative sentinels.
README quickstart shows `TTL foo` → `10` immediately after `EXPIRE foo 10`;
because remaining duration is floored, actual response can be `9` or `10`
depending on elapsed time (the server test allows both).

## Acceptance criteria
- `TTL` returns `-2` for missing key and for expired key.
- `TTL` returns `-1` for existing key without TTL (and after `PERSIST` or
  `SET` clears TTL).
- `TTL` returns whole seconds, truncating `1500ms` → `1` and `500ms` → `0`.
- Calling `TTL` on an expired entry deletes it (checked by contract test
  `TTLExpiredRemovesKey` asserting `Len() == 0` afterward).
- Wrong arg counts return exact error message.
- Works over TCP with RESP integer response.

## Tests
- `internal/command/ttl_test.go`: `TestTTLResponse` (subtests `missing`,
  `persistent`, `whole seconds`, `rounds down subsecond remainder`,
  `less than one second` using `ttlEngineStub`), `TestTTLWrongArgs`.
- `internal/storage/storagetest/contract.go`: `TTLMissing`, `TTLPersistent`,
  `TTLExpiring`, `TTLExpiredRemovesKey`, `SetClearsTTL`, `ExpireResetsTTL`.
- `internal/server/server_test.go`: `TestTTLOverWire`,
  `TestExistsAndPersistOverWire`.
- `internal/storage/mapengine/map_engine_bench_test.go`: `BenchmarkTTL`.

## Assumptions
- README says `TTL key | Remaining seconds, -1 without TTL, -2 if
  missing/expired`; code matches.
- README implicitly says expired keys report `-2`; code deletes them lazily as
  a side effect of `TTL`, which is consistent with the project's lazy-cleanup
  design.
- Handler source comment reads `// TTL key seconds` which is a comment typo;
  the implemented arity is exactly one argument (`key`).
