# Spec: PTTL, EXPIREAT, and PEXPIREAT Commands

## Goal
Add millisecond TTL reporting and absolute-deadline expiration commands for
Redis-compatible expiration control.

## Scope
- `PTTL key`: returns remaining TTL in milliseconds (`-1` persistent, `-2`
  missing/expired), truncating/rounding downward to integer milliseconds.
- `EXPIREAT key unix-seconds`: sets absolute expiration deadline in Unix
  seconds; returns `1` if key existed and deadline set, `0` if missing.
- `PEXPIREAT key unix-milliseconds`: same using Unix milliseconds.
- Latex/overdue timestamps (past or now) mark key logically expired; command
  returns `1` when key was present, matching Redis behavior.
- Argument validation: wrong arity returns command-specific arity errors;
  invalid/non-integer/overflow timestamps return
  `ERR value is not an integer or out of range`.
- All commands case-insensitive dispatch and binary-safe keys.
- Use injectable `Clock` for current-time comparison and deadline calculation.

## Non-goals
- Active TTL reaper (separate feature); expiration remains lazy unless reaper
  is enabled.
- Modifying `TTL`/`EXPIRE`/`PERSIST` return formats.
- `PTTL` options, `EXPIRETIME`, `PEXPIRETIME`, or relative millisecond
  `PEXPIRE` (not listed in `Plan.md`; `SET PX` belongs to `set-options`).
- Time zone interpretation; timestamps are Unix epoch values.
- Persistence of expiration metadata (persistence separate).

## Affected layers
- `internal/storage` — `Engine` gains millisecond TTL query and absolute
  expiration methods (or equivalents using `Clock`).
- `internal/storage/mapengine` — implements absolute `expiresAt` assignment
  from timestamps using injected clock; lazy expiry cleanup; missing handling.
- `internal/command` — handlers and registry entries for `PTTL`, `EXPIREAT`,
  `PEXPIREAT`; integer parsing via `internal/intparse`; RESP replies.
- `internal/protocol/resp2` — integer/error encoding (no protocol change).
- `internal/server` — dispatch/wire tests only.

## Behavior contract

### `PTTL key`
- Exactly one argument. Wrong count →
  `ERR wrong number of arguments for 'pttl' command`.
- Storage returns remaining duration and `ExpiryState`:
  - missing/expired → `resp2.Integer(-2)`; expired entry lazily removed.
  - persistent → `resp2.Integer(-1)`.
  - expiring → integer milliseconds (`remaining / time.Millisecond`), non-
    negative for live keys; e.g. 1500ms may return ~1499–1500, 500ms returns
    `500` or just under; expired deadline returns `-2`.

### `EXPIREAT key unix-seconds`
- Exactly two arguments. Wrong count →
  `ERR wrong number of arguments for 'expireat' command`.
- Parse timestamp as signed integer (64-bit parse via `intparse`; overflow
  error message as above).
- Convert Unix seconds to absolute `time.Time` and set expiry; if key missing
  return `0`; if present return `1`.
- Convert to `time.Time` carefully for overflow/out-of-range values; invalid
  values should produce Redis-compatible range error rather than wrap-around.
- Past/equal deadline sets expired deadline and returns `1` for a present key;
  subsequent reads treat key as expired.

### `PEXPIREAT key unix-milliseconds`
- Exactly two arguments. Wrong count →
  `ERR wrong number of arguments for 'pexpireat' command`.
- Same as `EXPIREAT` but timestamp in Unix milliseconds; parse signed integer
  with overflow error handling; set absolute deadline; return `1`/`0`.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced probe keys
(cleaned up afterward):

| Input | Shared Redis result |
| --- | --- |
| `PTTL missing` | `-2` |
| `PTTL` persistent key | `-1` |
| `PTTL` after `PEXPIRE 1500` | ~`1485` (remaining ms) |
| `EXPIREAT missing <future>` | `0` |
| `EXPIREAT key <now+100>` | `1`; `TTL` ≈ `99` |
| `PEXPIREAT key <now_ms+1500>` | `1`; `PTTL` ≈ `1476` |
| `EXPIREAT key 1` (past) | `1`; `EXISTS` → `0` |
| `EXPIREAT key abc` | `ERR value is not an integer or out of range` |

Plan implementation must reproduce these responses and arity errors; Redis
invalid-time edge messages for out-of-range timestamps should be included in
probe-verification tests.

## Acceptance criteria
- `PTTL` returns `-2`, `-1`, and millisecond values correctly for missing,
  persistent, and expiring keys; expired key is lazily removed.
- `EXPIREAT`/`PEXPIREAT` return `1` for present keys including past deadlines,
  `0` for missing keys, and set absolute expiry accurately per injected clock.
- Invalid timestamps and wrong argument counts return exact Redis-compatible
  errors without modifying state.
- Dispatch is case-insensitive; binary keys work; wire responses serialize as
  RESP integers.
- Deterministic fake-clock tests verify deadlines without `time.Sleep`.

## Tests
- Existing baseline: `internal/command/ttl_test.go` (`TestTTLResponse`,
  `TestTTLWrongArgs`), `internal/storage/storagetest/contract.go` TTL cases,
  `internal/server/server_test.go` `TestTTLOverWire`; no tests exist for PTTL /
  EXPIREAT / PEXPIREAT yet.
- Planned new tests: command stub tests for millisecond mapping and errors;
  storage/mapengine absolute-expiry tests with fake clock; contract tests for
  absolute deadlines; server wire tests; arity/invalid-integer/overflow cases;
  Redis compatibility probes with namespaced key cleanup.

## Assumptions
- `EXPIREAT`/`PEXPIREAT` use 64-bit Unix timestamps parsed via `intparse`;
  out-of-range `time.Time` conversions return the generic integer/range error.
- `PTTL` truncates sub-millisecond remainder (Go duration division toward
  zero), mirroring Redis whole-unit truncation observed for `TTL`.
- Deadlines equal to current time are treated as expired for subsequent
  operations consistent with Redis past-timestamp behavior.
- `PEXPIRE` (relative ms) is not added by this feature because `Plan.md` lists
  only `PTTL`, `EXPIREAT`, `PEXPIREAT`; `SET PX` is covered separately.
