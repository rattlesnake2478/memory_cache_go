# Spec: SET Options (EX, PX, NX, XX)

## Goal
Extend `SET key value` with Redis-compatible expiration and conditional
options `EX`, `PX`, `NX`, and `XX`.

## Scope
- `SET key value [EX seconds | PX milliseconds] [NX | XX]`.
- `EX seconds`: set relative TTL in seconds (positive integer); `PX`
  milliseconds (positive integer); mutually exclusive; invalid/zero/negative
  expiry returns Redis-style error.
- `NX`: only set if key does not exist (expired key treated missing); on
  failure return nil bulk, no mutation/TTL change.
- `XX`: only set if key exists (expired key treated missing); on failure return
  nil bulk, no mutation/TTL change.
- `NX` and `XX` mutually exclusive → `ERR syntax error`.
- Plain `SET key value` retains existing behavior (`+OK`, clears TTL).
- Unknown option/extra argument → `ERR syntax error`.
- Options order flexible as in Redis; option names case-insensitive.
- Atomic evaluation/set under storage lock (conditional check and value/TTL
  update must not race).
- Non-integer/overflow EX/PX argument → `ERR value is not an integer or out of
  range`; expiry <= 0 → `ERR invalid expire time in 'set' command`.
- Success returns simple string `OK`; failed NX/XX returns nil bulk `$-1`.

## Non-goals
- `SET` options `GET`, `KEEPTTL`, `EXAT`, `PXAT`, `IDLE` (not listed in
  `Plan.md`).
- `GETSET`, `MSET` conditionals, CAS/transactions.
- Active reaper/index changes; options use existing storage expiry semantics.
- Changing plain SET behavior or binary string model.

## Affected layers
- `internal/command` — parser for SET options in `handleSet`, validation and
  RESP replies; arity errors for malformed syntax.
- `internal/storage` — atomic conditional set API with optional absolute/relative
  TTL in `Engine`.
- `internal/storage/mapengine` — implement atomic NX/XX conditional set and TTL
  assignment/clear, expiry-aware existence, defensive copies.
- `internal/intparse` — parse EX/PX values (strict int64/appropriate range).
- `internal/server` — dispatch/wire tests.

## Behavior contract
- Syntax scanning after `args[1]`:
  - Accept tokens case-insensitively: `EX <n>`, `PX <n>`, `NX`, `XX`.
  - Reject duplicate conflicting options or unknown tokens with
    `ERR syntax error`; wrong token value for EX/PX propagated as integer error.
  - If both NX and XX present → `ERR syntax error`.
- Validation:
  - EX/PX value must parse integer; non-integer/overflow →
    `ERR value is not an integer or out of range`.
  - Value must be > 0; else `ERR invalid expire time in 'set' command`.
  - Convert EX to duration seconds, PX to milliseconds; avoid overflow.
- Conditional:
  - NX: if key live (exists and not expired) → nil bulk, no change; if missing/
    expired → set value (+TTL if provided), return `+OK`.
  - XX: if key missing/expired → nil bulk, no change; if live → set value
    (+TTL if provided), return `+OK`.
- Plain/conditional success:
  - With EX/PX: store value and set absolute expiry `now + duration` using
    storage clock; clear prior TTL if no EX/PX (plain SET semantics).
  - Without EX/PX: clear existing TTL.
  - Overwrite copies key/value; return `+OK`.
- Failed condition returns `resp2.BulkString(nil)` and must not create key,
  modify value, or change TTL.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced keys:

| Input | Shared Redis result |
| --- | --- |
| `SET k v EX 10` | `OK`; `TTL k` = `10` |
| `SET k2 v PX 1500` | `OK`; `PTTL k2` ≈ `1486` |
| `SET existing v NX` | nil bulk (no change) |
| `SET missing v NX` | `OK` |
| `SET missing v XX` | nil bulk |
| `SET existing v XX` | `OK` |
| `SET k v EX 0` | `ERR invalid expire time in 'set' command` |
| `SET k v EX abc` | `ERR value is not an integer or out of range` |
| `SET k v NX XX` | `ERR syntax error` |

Implement must match these responses and error strings; successful EX/PX set
corresponding TTL visible via existing/new TTL/PTTL commands.

## Acceptance criteria
- Plain SET behavior unchanged (`+OK`, clears TTL).
- EX/PX set correct expiry/PTTL; positive validation/errors exact.
- NX/XX return nil bulk on condition failure with no state/TTL mutation; success
  sets value/TTL and returns OK; expired keys treated missing.
- Conflicting/unknown options return `ERR syntax error`; invalid numbers return
  exact integer error; zero/negative expiry returns exact invalid-expire error.
- Conditional check and write atomic under concurrency (no race/lost update).
- Wire tests and Redis probes match; probe keys cleaned.

## Tests
- Existing baseline: `internal/command/registry_test.go` (`TestSetThenGet`,
  `TestSetWrongArgs`, `TestSetEmptyValue`), storage contract `SetClearsTTL`
  etc.; no SET option tests exist.
- Planned new tests: handler tests for each option/combinations/errors/order/
  case-insensitivity; storage contract atomic conditional set and TTL cases;
  concurrency test for NX/XX; server wire tests; Redis probes with namespaced
  cleanup; benchmarks.

## Assumptions
- Option parser accepts options in any order (Redis accepts `NX EX 10` etc.)
  except mutually exclusive duplicates; exact combination errors verified
  against Redis during implementation.
- EX/PX parsed as signed integer with checked multiplication to duration; range
  boundaries documented by tests/probes.
- Failed conditional SET returns RESP nil bulk (`$-1`, same as GET missing),
  confirmed by RESP framing/probes.
- `Plan.md` explicitly lists these four options; other Redis SET options are
  out of scope for this feature.
