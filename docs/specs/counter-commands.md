# Spec: Counter Commands (INCR, DECR, INCRBY)

## Goal
Implement atomic conversion/increment/decrement of string integer values with
Redis-compatible overflow and non-integer errors.

## Scope
- `INCR key`: increment integer value by 1; missing key treated as `0` then
  incremented to `1`; returns RESP integer new value.
- `DECR key`: decrement by 1; missing key treated as `0` then `-1`.
- `INCRBY key increment`: increment by signed 64-bit integer argument; missing
  key treated as `0`; returns new value integer.
- Existing value must parse as decimal integer (same strict syntax as Redis
  integer values; invalid → error without modifying key).
- Overflow/underflow of int64 returns exact Redis-style error
  `ERR increment or decrement would overflow`; non-integer value or invalid
  increment returns `ERR value is not an integer or out of range`.
- Preserve existing TTL on increment (probe TTL remains 100).
- Atomic under storage lock; binary-safe keys; case-insensitive dispatch.
- Wrong arity errors for each command.

## Non-goals
- `DECRBY`, `INCRBYFLOAT`, hashes/fields, or arbitrary-precision integers.
- Float/double parsing or leading/trailing whitespace tolerance.
- Changing SET/GET string storage model (values remain byte slices).
- Adding counters metrics (observability separate).

## Affected layers
- `internal/storage` — atomic counter/incr-by operation on `Engine` to avoid
  read-modify-write races and preserve TTL.
- `internal/storage/mapengine` — implement atomic parse/modify/format under
  write lock; expiration-aware behavior.
- `internal/command` — handlers/registry for `INCR`, `DECR`, `INCRBY`; parse
  increment with `intparse.ParseInt64`; error mapping.
- `internal/intparse` — reused for argument/value parsing (or equivalent strict
  int64 parser).
- `internal/server` — dispatch/wire test coverage.

## Behavior contract
- `INCR key`: arity !=1 →
  `ERR wrong number of arguments for 'incr' command`.
- `DECR key`: arity !=1 →
  `ERR wrong number of arguments for 'decr' command`.
- `INCRBY key increment`: arity !=2 →
  `ERR wrong number of arguments for 'incrby' command`.
- Missing key: initialize numeric value to 0 for arithmetic (does not require
  creating value before computation); final value stored as decimal ASCII bytes
  with no leading zeros/plus; TTL absent (new key persistent).
- Existing key:
  - Parse value as signed int64 strictly; invalid syntax/range →
    `ERR value is not an integer or out of range`; key unchanged.
  - Preserve existing TTL (`expiresAt` unchanged) while replacing value.
  - Expired key treated missing (consistent expiration semantics).
- Arithmetic:
  - Overflow positive/negative → `ERR increment or decrement would overflow`;
    key unchanged.
  - `DECR` behaves as increment by -1 with same overflow rules.
  - `INCRBY` increment parsed with `intparse.ParseInt64`; invalid/overflow
    argument → `ERR value is not an integer or out of range`.
  - Edge cases: incrementing `-9223372036854775808` by `-1` or max by `+1`
    overflow error; `INCRBY` with `-9223372036854775808` and positive value
    requires checked arithmetic; no wrap.
- Response integer formatting uses RESP integer (`:n\r\n`).

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced keys:

| Input | Shared Redis result |
| --- | --- |
| `SET k 10`; `INCR k` | `11` |
| `DECR k` | `10` |
| `INCRBY k 5` | `15` |
| `INCRBY k -3` | `12` |
| `INCR missing` | `1` |
| `DECR missing` | `-1` |
| `SET k abc`; `INCR k` | `ERR value is not an integer or out of range` |
| `INCRBY k abc` | `ERR value is not an integer or out of range` |
| `SET k 9223372036854775807`; `INCR k` | `ERR increment or decrement would overflow` |
| `SET k -9223372036854775808`; `DECR k` | `ERR increment or decrement would overflow` |
| `INCR` on key with TTL 100 | TTL remains `100` |

Implement must match responses/errors and preserve TTL.

## Acceptance criteria
- INCR/DECR/INCRBY produce correct integer results for positive/negative values
  and missing keys; responses are RESP integers.
- Invalid existing value and invalid/overflowing INCRBY argument return exact
  errors and leave value/TTL unchanged.
- Positive/negative int64 overflow errors exact; no wrap-around.
- TTL preserved on existing keys; new keys persistent; expired keys handled as
  missing.
- Atomic under concurrency (two clients INCR same key yield sum, no lost
  update; race detector clean).
- Wrong arity messages exact; case-insensitive; binary keys work.

## Tests
- Existing baseline: no counter commands/tests; existing `intparse` tests
  (`TestParseInt64`, fuzz/alloc) and command test patterns/storage contract.
- Planned new tests: handler stub tests for arity, error mapping, forwarding;
  storage/contract tests for atomic increment, TTL preservation, overflow,
  missing/expired keys; concurrency test with many goroutines incrementing;
  server wire tests; Redis probes with namespaced cleanup; dispatch benchmarks.

## Assumptions
- Values are parsed with strict decimal syntax supported by `intparse`
  (optional sign, digits only) consistent with `ParseInt64`; Redis compatibility
  for leading `+` in stored values should be verified with probe if relevant.
- New keys created by counters have no TTL; existing TTL is preserved.
- Atomic increment is implemented inside storage to satisfy concurrency
  requirements; handler-only read-modify-write is not acceptable.
- `Plan.md` groups INCR/DECR/INCRBY; one spec/plan covers them.
