# Spec: Basic Commands (PING, TYPE, STRLEN, APPEND)

## Goal
Add basic Redis string/introspection commands needed for client compatibility
and string manipulation: `PING`, `TYPE`, `STRLEN`, and `APPEND`.

## Scope
- `PING [message]`:
  - No args → simple string `PONG`.
  - One arg → bulk string echo of message bytes.
  - Two or more args → arity error.
- `TYPE key`:
  - Existing key (only byte-string type exists) → simple string `string`.
  - Missing/expired key → simple string `none`.
  - Wrong arity → arity error.
- `STRLEN key`:
  - Existing key → integer byte length of value (binary length).
  - Missing/expired key → integer `0`.
  - Wrong arity → arity error.
- `APPEND key value`:
  - Missing key → creates value; returns integer new length.
  - Existing key → appends bytes; returns integer new total length.
  - Preserves existing TTL (Redis probe: TTL stays ~100).
  - Empty value append still returns current length / creates empty key? Match
    Redis behavior via probe/tests.
  - Binary-safe key/value; wrong arity error.
- Commands case-insensitive; registered in command registry; handlers return
  RESP values, no direct TCP knowledge.

## Non-goals
- PING in pub/sub mode or multi-message PING.
- TYPE for non-string types (none exist yet).
- `SET`/`GET` changes, SUBSTR/GETRANGE, STRLEN on binary-safe only.
- APPEND on missing key with TTL option; no new command options.
- Numeric conversion/integer storage (strings remain byte slices).
- RESP3/HELLO/PING compatibility negotiation.

## Affected layers
- `internal/command` — registry entries and handlers for four commands;
  argument validation; RESP replies.
- `internal/storage` — `Engine` needs append-atomic operation and string length
  (or existing Get/Set composition; append should be atomic under storage lock).
- `internal/storage/mapengine` — implement append preserving TTL and copies,
  length query, type/existence query.
- `internal/protocol/resp2` — existing simple/bulk/integer values/errors.
- `internal/server` — dispatch/wire test coverage.

## Behavior contract
- Errors (exact messages follow existing style):
  - `PING` >1 arg: `ERR wrong number of arguments for 'ping' command`.
  - `TYPE` !=1 arg: `ERR wrong number of arguments for 'type' command`.
  - `STRLEN` !=1 arg: `ERR wrong number of arguments for 'strlen' command`.
  - `APPEND` !=2 args: `ERR wrong number of arguments for 'append' command`.
- `PING` no arg → `resp2.SimpleString("PONG")`; `PING hello` →
  `resp2.BulkString([]byte("hello"))` preserving binary bytes.
- `TYPE` returns simple string `none` or `string` (expired key treated
  missing and lazily cleaned if storage supports).
- `STRLEN` returns RESP integer byte count; empty value → `0`; binary value
  counts all bytes.
- `APPEND` atomically reads/extends under storage lock, returns byte length as
  RESP integer, creates key when absent, retains existing expiration deadline,
  avoids mutating caller slices; `APPEND key ""` on existing returns current
  length; on missing creates empty string length `0`.
- All commands work over TCP and respect case-insensitive dispatch.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced keys:

| Command | Shared Redis observation |
| --- | --- |
| `PING` | `PONG` (simple string) |
| `PING hello` | `hello` (bulk string) |
| `PING a b` | `ERR wrong number of arguments for 'ping' command` |
| `TYPE missing` | `none` |
| `TYPE stringKey` | `string` |
| `STRLEN missing` | `0` |
| `STRLEN key` with `hello` | `5` |
| `APPEND missing ab` | `2` |
| `APPEND key cd` after `ab` | `4`; `GET` → `abcd` |
| `APPEND` on key with TTL 100 | TTL remains `100` (preserved) |

`TYPE` on other Redis types returns their type names (`list`, `hash`, ...);
this server only supports strings, so only `none`/`string` are expected.

## Acceptance criteria
- All four commands registered, case-insensitive, with exact arity errors.
- PING returns `+PONG` with no arg and echoes arbitrary bytes as bulk string
  with one arg; rejects extra args.
- TYPE reports `none` for missing/expired and `string` for existing keys.
- STRLEN returns byte length including binary and empty (`0`).
- APPEND creates/appends atomically, returns new length, preserves TTL, and
  passes race/contract tests.
- Wire tests over TCP and Redis comparison probes match; probe keys cleaned.

## Tests
- Existing baseline: registry dispatch pattern in
  `internal/command/registry_test.go`; storage contract suite; server wire
  helpers in `internal/server/server_test.go`; no tests exist for these four
  commands.
- Planned new tests: command unit tests for each command response/arity/binary
  cases; storage contract tests for append preserving TTL/defensive copy;
  server wire tests; Redis compatibility probes (PING/TYPE/STRLEN/APPEND).
- Benchmarks for dispatch/append/stlen.

## Assumptions
- Append empty value to missing key creates an existing empty string key
  (matches Redis `EXISTS`/`STRLEN` behavior; verify with Redis probe during
  implementation).
- TYPE needs no type enum yet because only byte strings exist; future types
  extend mapping.
- `Plan.md` groups these four commands in one bullet; one spec/plan covers the
  group, with separate slices or handlers inside.
