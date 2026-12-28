# Spec: RESP2 Size and Depth Limits

## Goal
Protect the server from oversized RESP inputs and pathological nested arrays by
configuring limits on array nesting depth and string/line lengths, rejecting
violations before unbounded allocation or recursion.

## Scope
- Configurable limits on RESP2 parsing:
  - maximum array nesting depth (default chosen to prevent stack exhaustion);
  - maximum string length for simple strings/errors and line-based headers;
  - existing bulk string and array element count limits remain and become
    configurable/centralized rather than hard-coded only.
- Limits enforced during parsing before allocating payload buffers or
  recursing into nested arrays; malformed/over-limit input returns a protocol
  error and causes the server to close the connection as it does for other
  parse failures.
- Reader construction supports default limits and optional limit overrides
  (functional options or config struct) for tests/operators.
- Error messages identify the violated limit and are logged by the server like
  existing read errors; no RESP response is guaranteed for framing errors.
- Server/binary wiring exposes configuration needed for the limits or uses
  documented defaults consistently.

## Non-goals
- Full Redis `proto-max-bulk-len`/config machinery or runtime `CONFIG SET`.
- Inline protocol limits, RESP3 types, streaming/chunked values.
- Per-connection adaptive limits or rate limiting (related to
  `connection-limits`).
- Changing valid RESP2 encoding/decoding semantics for inputs under limits.
- Protecting against CPU-only patterns except via nesting depth limit.

## Affected layers
- `internal/protocol/resp2` — `Reader` limit configuration, depth tracking in
  `readArray`, line/string length checks in `readLine`/`readSimpleString`/
  `readError`/headers, error reporting.
- `internal/server` — passes configured/default limits into each reader; logs
  protocol errors and closes connection.
- `cmd/memory-cache` — optional flags/config wiring for limits if exposed.
- No storage/command behavior changes.

## Behavior contract
- Defaults preserve currently documented limits: bulk payload max 512 MiB and
  array element max 1,048,576 (current `maxBulkLen`/`maxArrayLen`), plus new
  nesting depth limit (for example 32) and simple/error/header line length limit
  (for example 64 KiB or a documented value) that reject oversized input.
- All limits are checked using integer arithmetic before allocating the
  corresponding buffer; negative/nil semantics (`$-1`, `*-1`) remain accepted.
- Nested arrays increment depth on entry and decrement on exit; exceeding the
  configured max depth returns a protocol error without further recursion.
- Oversized simple/error line or integer header returns a protocol error once
  the limit is exceeded (without reading/allocating unbounded data).
- Bulk length limits are enforced before `make([]byte, n)`; array element count
  before allocating `[]Value`; existing negative-length errors are preserved.
- Configuring a limit of zero or negative is rejected/validated (or documented
  as using defaults) consistently in Reader construction.
- Valid inputs at exactly the maximum limit succeed; one beyond the limit fails
  with an error containing "too long"/"too deep"/"too big" as applicable.
- Server behavior on protocol limits matches existing protocol-error handling:
  log read error and close that connection; other connections unaffected.

## Redis compatibility
Redis likewise bounds bulk strings (default 512 MB) and protects parser
resources; exact Redis protocol error text for depth/line limits is not part of
the normal command contract and is not required. Wire behavior for valid RESP2
commands remains identical and shared Redis probes for normal commands continue
to pass. Malformed/over-limit requests are rejected as protocol errors rather
than executed.

## Acceptance criteria
- Reader tests cover valid boundary, one-over-limit, negative sentinel, and
  deeply nested arrays for each configurable limit.
- Over-limit bulk/array inputs fail before huge allocations (asserted via
  allocation/behavior tests where practical).
- Default limits preserve existing reader test behavior; existing fuzz harness
  runs without panics or unbounded resource use.
- Server closes connection on parser limit error and remains healthy for other
  clients.
- `go test -race ./...`, `go vet ./...`, and parser fuzzing pass.

## Tests
- Existing baseline: `internal/protocol/resp2/reader_test.go`
  (`TestReadBulk*`, `TestReadArray*`, `TestReadArrayWithNestedArray`,
  `TestReadLineJustOverBufSize`, negative length cases),
  `internal/protocol/resp2/reader_fuzz_test.go` (`FuzzReadValue`),
  `internal/server/server_test.go` (`TestProtocolErrorClosesConnection`).
- Planned new tests: table tests for depth limit boundaries, line/simple/error
  length limits, configurable bulk/array limits, Reader option validation,
  allocation guard tests, server connection behavior after limit error, fuzz
  regression corpus for over-limit frames.

## Assumptions
- Concrete default values beyond current bulk/array constants are design
  choices (suggested depth 32, line length 64 KiB) and must be documented in
  code/spec once selected; tests use configurable small limits for precision.
- Configurability is via reader options/config passed from server; exposing
  CLI flags is optional unless server config requires it.
- Existing bulk/array limits remain at least as strict as today.
- This feature is planned and not yet implemented.
