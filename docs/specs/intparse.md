# Spec: Allocation-Free Integer Parsing (`internal/intparse`)

## Goal
Parse signed base-10 integers directly from byte slices without allocations,
providing exact error categories and int64/int32 range checks for RESP2 headers
and command arguments.

## Scope
- `ParseInt64(input []byte) (int64, error)`:
  - Base-10 signed integer parsing with optional single leading `+` or `-`.
  - Leading zeros accepted; negative zero parses to `0`.
  - Exact `math.MinInt64` / `math.MaxInt64` support.
  - ASCII digits `0`–`9` only; whitespace, empty input, lone sign, signs in
    wrong position, and non-digits rejected.
- `ParseInt32(input []byte) (int32, error)`:
  - Calls `ParseInt64`, then verifies range `[-2147483648, 2147483647]`.
  - Returns `ErrOverflow` if int64 succeeds but value outside int32 range.
- Sentinel errors `ErrEmpty`, `ErrInvalidSyntax`, `ErrOverflow` suitable for
  `errors.Is`.
- Zero heap allocations per call on both success and error paths (measured in
  tests for representative inputs).
- Used by `internal/protocol/resp2` for RESP integer/bulk/array headers
  (`ParseInt64`) and by `internal/command` for `EXPIRE` seconds
  (`ParseInt32`).

## Non-goals
- Floating point, hex/octal/binary bases, underscores separators, or Unicode
  digits.
- Whitespace trimming or locale-aware parsing.
- Parsing `uint64` or arbitrary-precision integers.
- Distinguishing int32 overflow from int64 overflow via distinct sentinel
  (both return `ErrOverflow`).
- Historical `strconv.ParseInt` compatibility for base/bit-size parameters.
- Accepting Redis's wider EXPIRE range or rejecting leading `+` (callers'
  compatibility deviations are documented in the EXPIRE spec).

## Affected layers
- `internal/intparse` — `intparse.go`: constants/limits, sentinel errors,
  `ParseInt64`, `ParseInt32`.
- `internal/protocol/resp2` — `reader.go` `readInt` uses `ParseInt64` for `:`,
  bulk length, and array length headers; error wrapped as `protocol: %w`.
- `internal/command` — `handlers.go` `handleExpire` uses `ParseInt32` for
  seconds argument; error mapped to
  `ERR value is not an integer or out of range`.
- No dependency on storage, glob, server, or RESP types.

## Behavior contract

### Errors

| Condition | Error |
| --- | --- |
| `len(input) == 0` | `ErrEmpty` (`intparse: empty input`) |
| sign only (`"+"`, `"-"`), invalid character, whitespace, double sign | `ErrInvalidSyntax` (`intparse: invalid syntax`) |
| parsed magnitude exceeds int64 limit (or int32 limit for `ParseInt32`) | `ErrOverflow` (`intparse: integer overflow`) |

Priority: empty checked first; then sign stripped; if nothing remains →
`ErrInvalidSyntax`; loop over bytes rejects non-digit before overflow check on
that byte; overflow detected while accumulating using safe
`n > (limit-digit)/10` guard.

### ParseInt64

- Negative flag set for leading `-`; leading `+` consumed but positive.
- `limit` is `maxInt64Abs` (`1<<63 - 1`) for positive, incremented to `1<<63`
  for negative so `-9223372036854775808` is accepted.
- Accumulates in `uint64`.
- Positive return `int64(n)`.
- Negative with `n == maxInt64Abs+1` returns `minInt64`; otherwise `-int64(n)`.
- Tabulated tested inputs include: `"0"`, `"42"`, `"-42"`, `"+42"`, `"00042"`,
  `"-0"`, `"9223372036854775807"`, `"-9223372036854775808"`, `""`, `"-"`,
  `"+"`, `" 1"`, `"1 "`, `"12x"`, `"--1"`, `"9223372036854775808"`,
  `"-9223372036854775809"`.

### ParseInt32

- Delegates to `ParseInt64`; propagates any parse error unchanged.
- If result `< -1<<31` or `> 1<<31-1` returns `ErrOverflow`.
- Otherwise returns `int32(n)`.
- Tabulated tested inputs include `"0"`, `"+42"`, `"-42"`, max/min int32,
  `"2147483648"`, `"-2147483649"`, `"9223372036854775808"`, `"3.14"`, `""`.

### Properties

- Allocation-free: `testing.AllocsPerRun` asserts `0` allocations for
  `ParseInt64("3600")`, `ParseInt64("-3600")`, and `ParseInt32("3600")`.
- Deterministic; fuzz property: any successful parse formatted with
  `strconv.FormatInt(got, 10)` parses back to the same `int64`.

## Redis compatibility
`intparse` is an internal package with no direct wire interface, but its
behavior is observable through callers:
- RESP2 integer headers/values accept leading `+` (e.g. `:+7\r\n`) because
  `ParseInt64` does; Redis clients normally emit canonical signed decimals, and
  RESP2 grammar typically allows optional sign.
- `EXPIRE` uses `ParseInt32`; shared Redis probes showed Redis rejects
  `EXPIRE key +10` with `ERR value is not an integer or out of range` while
  this project accepts `+10` and returns `1`.
- Shared Redis accepted `EXPIRE key 2147483648` and `-2147483649` (returns `1`)
  while `ParseInt32` rejects both as `ErrOverflow`, causing the command layer to
  return `ERR value is not an integer or out of range`.
- Non-integer syntax and int64-overflow probes (`notanumber`,
  `99999999999999999999`) matched Redis: both return
  `ERR value is not an integer or out of range`.
These command-level differences are intentional according to existing tests
(`TestExpireIntegerSyntaxAndRange`) and recorded in `command-expire.md`.

## Acceptance criteria
- All `ParseInt64` and `ParseInt32` table cases return expected value or exact
  sentinel error (`errors.Is`).
- Boundary values `MaxInt64`, `MinInt64`, `MaxInt32`, `MinInt32` parse exactly;
  one past each boundary returns `ErrOverflow`.
- Empty input returns `ErrEmpty`; syntax errors return `ErrInvalidSyntax`.
- Successful parses allocate 0 bytes/0 allocs per call for tested inputs.
- `FuzzParseInt64` passes with canonical round-trip property.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- `internal/intparse/intparse_test.go`: `TestParseInt64` (table with 18 cases
  including zero, signs, leading zeros, negative zero, min/max int64, empty,
  lone signs, whitespace, letters, double minus, positive/negative overflow),
  `TestParseInt32` (10 cases including int32 boundaries and int64 overflow),
  `TestParseIntNoAlloc` (positive/negative, asserts 0 allocs),
  `TestParseInt32NoAlloc` (asserts 0 allocs), `FuzzParseInt64` (round-trip
  property), `BenchmarkParseInt64` (`-3600` input).
- Indirect RESP2 coverage in `internal/protocol/resp2/reader_test.go`
  (`TestReadInteger`, `TestReadNegativeInteger`,
  `TestReadIntegerWithPlusSign`, bulk/array header parsing) and
  `FuzzReadValue`.
- Indirect command coverage in `internal/command/registry_test.go`
  (`TestExpireInvalidInteger`, `TestExpireIntegerSyntaxAndRange`,
  `TestExpireOverflow`).

## Assumptions
- Leading `+` acceptance and int32-only range are current deliberate behavior
  covered by tests even though shared Redis differs; documented as
  compatibility deviations rather than changed.
- Reusing `ErrOverflow` for both int64 and int32 overflow is sufficient; callers
  map any error to a generic Redis range error.
- The README does not document `intparse` details beyond listing it in the
  architecture diagram as allocation-free integer parsing from bytes, which
  matches the package.
