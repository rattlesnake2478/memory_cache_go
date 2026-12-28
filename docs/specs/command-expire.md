# Spec: EXPIRE Command

## Goal
Attach or replace a per-key time-to-live in seconds so the key becomes
unavailable after the deadline; report whether the key existed.

## Scope
- Command name `EXPIRE`, case-insensitive dispatch.
- Exactly two arguments: key and integer seconds.
- Seconds parsed with `intparse.ParseInt32` (signed 32-bit range, optional
  leading `+`/`-`, ASCII digits only, no whitespace).
- On success, storage sets `expiresAt = time.Now() + time.Duration(seconds)*time.Second`.
- Returns RESP integer `1` if the key was physically present (including
  non-positive seconds, which logically expire a live key), `0` if missing.
- Invalid/non-integer or out-of-int32-range seconds returns
  `ERR value is not an integer or out of range` and does not alter the key.
- Overwrites any previous TTL.

## Non-goals
- `EXPIRE` options (`NX`, `XX`, `GT`, `LT`) and `PEXPIRE`/`EXPIREAT`/`PEXPIREAT`.
- Accepting seconds wider than int32, or Redis's rejection of leading `+`.
- Deleting a live key physically at the exact moment of `EXPIRE 0`/negative;
  expiration is lazy (key is logically expired and removed on next access).
- Active expiration reaper.
- Returning remaining TTL (`TTL` is a separate command).

## Affected layers
- `internal/protocol/resp2` — integer error/response encoding.
- `internal/intparse` — `ParseInt32` validates syntax and int32 range.
- `internal/command` — `registry.go` registers `EXPIRE`; `handlers.go`
  `handleExpire` validates arity, parses seconds, converts to `time.Duration`,
  calls `e.Expire`.
- `internal/storage` — `Engine.Expire(key []byte, ttl time.Duration) bool`.
- `internal/storage/mapengine` — `MapEngine.Expire` locks, checks missing,
  deletes already-expired stale entry (returning true), else sets
  `expiresAt = time.Now().Add(ttl)`.
- `internal/server` — dispatches over TCP and writes response/error.

## Behavior contract
- `len(args) != 2` → `resp2.Error("ERR wrong number of arguments for 'expire' command")`.
- Parse `args[1]` with `intparse.ParseInt32`:
  - Accepted: `0`, positive/negative decimals, optional single leading `+` or
    `-`, leading zeros; range `[-2147483648, 2147483647]`.
  - Rejected with `resp2.Error("ERR value is not an integer or out of range")`:
    empty, non-digit chars, leading/trailing spaces, lone sign, overflow beyond
    int64, or int64 value outside int32 range.
  - On parse failure the key is untouched and connection stays open.
- On valid parse:
  - Calls `e.Expire(key, time.Second*time.Duration(ttl))`.
  - If storage returns `true` → RESP integer `1`; `false` → `0`.
  - Missing key → `0`.
  - Existing persistent/expiring live key → sets new `expiresAt`, overwriting
    old TTL, returns `1`.
  - `ttl == 0` or `ttl < 0` → storage sets `expiresAt` at/before now and returns
    `1`; `GET`/`TTL`/`EXISTS`/`KEYS` later treat key as expired and remove it.
  - Physically present but already logically expired entry → `MapEngine.Expire`
    deletes it and returns `true` → `1`.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced keys:

| Input | Shared Redis | This server |
| --- | --- | --- |
| `EXPIRE missing 10` | `0` | `0` |
| `EXPIRE key 10` on live key | `1` | `1` |
| `EXPIRE key 0` on live key | `1`; key becomes unavailable | `1`; key becomes logically expired, lazily removed |
| `EXPIRE key -1` on live key | `1`; key becomes unavailable | `1`; key becomes logically expired, lazily removed |
| `EXPIRE key notanumber` | `ERR value is not an integer or out of range` | identical |
| `EXPIRE key 99999999999999999999` | `ERR value is not an integer or out of range` | identical |
| `EXPIRE key +10` | `ERR value is not an integer or out of range` (Redis rejects `+`) | `1` (leading `+` accepted by `intparse`) |
| `EXPIRE key 2147483648` | `1` (Redis accepts wider range) | `ERR value is not an integer or out of range` (int32 bound) |
| `EXPIRE key -2147483649` | `1` | `ERR value is not an integer or out of range` |
| `EXPIRE` on logically expired key after `PEXPIRE 1` + sleep | `0` | `1` (deletes stale physical entry and reports present) |
| `EXPIRE` wrong arg count | `ERR wrong number of arguments for 'expire' command` | identical |

Three documented deviations exist: accepting `+10`, enforcing int32 bounds, and
treating a physically present expired key as a successful `EXPIRE`. The first two
are explicitly asserted by `TestExpireIntegerSyntaxAndRange`.

## Acceptance criteria
- Valid `EXPIRE key 10` on live key returns `1` and sets expiry; TTL reports
  remaining seconds; key is gone after deadline.
- `EXPIRE` on missing key returns `0`.
- `EXPIRE key 0` and negative seconds return `1` for a present key and cause
  subsequent `GET` to return nil.
- `EXPIRE` overwrites an existing TTL.
- Non-numeric input, int64 overflow, values above `2147483647` or below
  `-2147483648` return the exact error and leave key intact.
- Leading `+` and leading zeros accepted; `+10` sets TTL.
- Wrong argument count returns exact arity error.
- Works over TCP with RESP integer replies.

## Tests
- `internal/command/registry_test.go`: `TestExpire`,
  `TestExpireNonPositiveDeletes`, `TestExpireInvalidInteger`,
  `TestExpireIntegerSyntaxAndRange` (subtests `plus sign`, `max int32`,
  `min int32`, `above max int32`, `below min int32`), `TestExpireOverflow`,
  `TestCommandCaseInsensitive` (shared).
- `internal/command/bench_test.go`: `BenchmarkDispatchExpire`.
- `internal/storage/storagetest/contract.go`:
  `ExpireThenGetAfterDeadline`, `ExpireMissing`, `ExpireNonPositiveDeletes`,
  `ExpireResetsTTL`, `SetClearsTTL`, `TTLExpiring`, `PersistRemovesTTL`.
- `internal/storage/mapengine/map_engine_fuzz_test.go`:
  `FuzzOperationsSequence` (case 2 long Expire keeps key).
- `internal/server/server_test.go`: `TestTTLOverWire`,
  `TestExistsAndPersistOverWire`.
- `internal/storage/mapengine/map_engine_bench_test.go`: `BenchmarkExpire`,
  `BenchmarkGetExpired`.

## Assumptions
- README's `EXPIRE key seconds | 1 if TTL was set, 0 if the key is missing`
  matches the ordinary cases but omits the int32 range restriction, `+` sign
  acceptance, and the stale-physical-key behavior; these are asserted in code
  tests and documented above.
- README example showing `TTL foo` = `10` immediately after `EXPIRE foo 10` is
  illustrative; the handler truncates remaining duration to whole seconds, so
  `9` or `10` can be returned depending on elapsed time (server test accepts
  both).
- Non-positive TTL lazily expiring rather than immediately deleting is
  consistent with the storage lazy-expiration design and contract tests.
