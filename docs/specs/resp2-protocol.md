# Spec: RESP2 Protocol

## Goal
Parse RESP2 wire bytes into typed values and serialize typed values back to RESP2
so the server and command layers can exchange Redis-compatible frames without
knowing about each other.

## Scope
- `resp2.Reader` reads exactly one complete top-level RESP2 value per
  `ReadValue` call from an `io.Reader` (wrapped in a `bufio.Reader` unless the
  input is already one).
- Supported prefixes: `+` simple string, `-` error, `:` integer, `$` bulk
  string, `*` array.
- Arrays may contain nested arrays and any mix of RESP2 value types.
- Nil bulk strings (`$-1\r\n`) and empty bulk strings (`$0\r\n\r\n`) round-trip
  distinctly.
- Length limits enforced before allocation: bulk string at most
  `512 * 1024 * 1024` bytes, array at most `1_048_576` items.
- Negative lengths other than `-1` are rejected; integer headers are parsed
  with `internal/intparse.ParseInt64`.
- CRLF validation on line-based values, bulk payload trailers, and CRLF-only
  reads; long lines beyond the default 4096-byte `bufio` buffer use a slow path
  that accumulates chunks.
- `resp2.Writer` and the `Value` implementations serialize values in RESP2 wire
  format to an `io.Writer`; `BulkString(nil)` serializes as `$-1\r\n` and a
  non-nil empty slice as `$0\r\n\r\n`.
- Typed constructors and accessors: `SimpleString`, `Error`, `Integer`,
  `BulkString`, `Array`; `ErrorValue.Message()`, `BulkStringValue.Bytes()`,
  `ArrayValue.Items()`.

## Non-goals
- RESP3 types (maps, sets, booleans, doubles, big numbers, push, attributes).
- Inline (telnet-style) commands or command-name parsing.
- Knowledge of commands, keys, storage, or TCP connection lifecycle.
- Application-level output buffering or explicit flush; `Writer` writes directly
  to the supplied `io.Writer`.
- A maximum nesting depth for arrays or a maximum length for simple/error lines.
- Validation that simple strings or errors contain no embedded CR/LF bytes.
- Preserving a `*-1` nil array on the wire: `Reader` maps `*-1` to `Array(nil)`,
  while `ArrayValue.WriteTo` always emits `*<len>` (`*0` for nil/empty items).
- Streaming partial values, cancelling a read, or recovery from malformed input.

## Affected layers
- `internal/protocol/resp2` — `reader.go`, `writer.go`, `value.go`: wire parser,
  writer wrapper, typed `Value` implementations and constructors.
- `internal/intparse` — `ParseInt64` parses RESP integer headers/values from
  `[]byte` without allocation.
- `internal/server` — creates one `Reader` and one `Writer` per TCP connection
  and writes command replies through `Writer.WriteValue`.
- `internal/command` — builds `resp2.Value` replies (`BulkString`, `Integer`,
  `SimpleString`, `Error`, `Array`); never touches TCP.
- `internal/storage`, `internal/storage/mapengine`, `internal/glob` — store and
  match binary data only; they do not depend on the protocol package.

## Behavior contract

### Reading

`ReadValue() (Value, error)`:

| Input prefix | Result | Notes |
| --- | --- | --- |
| `+<text>\r\n` | `SimpleStringValue` | `readLine` validates trailing `\r\n`; missing CRLF → `protocol: malformed line` |
| `-<text>\r\n` | `ErrorValue` | same line handling as simple string |
| `:<int>\r\n` | `IntegerValue` | parsed with `intparse.ParseInt64`; `+` sign accepted |
| `$<n>\r\n<payload>\r\n` | `BulkStringValue` | `$-1` → `BulkString(nil)`; `$0` → empty non-nil slice; `n < -1` → error; `n > maxBulkLen` → error before allocation; payload read with `io.ReadFull`; trailing two bytes must be `\r\n` |
| `*<n>\r\n<items>` | `ArrayValue` | `*-1` → `Array(nil)`; `n < -1` → error; `n > maxArrayLen` → error; `n == 0` → empty array; otherwise reads exactly `n` nested `ReadValue` results |
| anything else | error | `protocol: unexpected prefix %q` |

Error details:
- Empty stream at the first prefix byte returns `io.EOF`.
- EOF while reading a line/header is wrapped as `io.ErrUnexpectedEOF` via
  `wrapErr` in `readInt`/`readSimpleString`; truncated bulk payload returns
  `io.ErrUnexpectedEOF` from `io.ReadFull`.
- Malformed CRLF in a line, missing bulk trailer CRLF, unknown prefix,
  oversized bulk/array lengths, and invalid negative lengths return ordinary
  errors (no panic).
- `readLine` returns a slice valid only until the next read from the underlying
  `bufio.Reader`; parsed simple strings/errors convert it to `string`, while
  bulk strings allocate their own payload buffer.
- Nested arrays recurse through `ReadValue`; no depth counter exists.
- `NewReader` reuses an existing `*bufio.Reader` when passed one; otherwise it
  wraps the reader with `bufio.NewReader`.

### Serializing

- `NewWriter(w io.Writer) *Writer`; `WriteValue(v Value) error` calls
  `v.WriteTo(w)` and discards the byte count.
- `SimpleStringValue` → `+<s>\r\n`; `ErrorValue` → `-<msg>\r\n`;
  `IntegerValue` → `:<n>\r\n`.
- `BulkStringValue` with `b == nil` writes a single `$-1\r\n` write. Otherwise
  it builds a header `$<len>\r\n` in a stack buffer and performs three
  sequential `Write` calls: header, payload, trailing `\r\n`.
- `ArrayValue` writes `*<len(items)>\r\n` then calls `WriteTo` on each item
  recursively. `Array(nil)` and empty array both serialize as `*0\r\n`.
- Accessors return the underlying data without copying: `Bytes()` returns the
  bulk slice and `Items()` returns the items slice.

## Redis compatibility
- Wire format matches standard RESP2 simple string, error, integer, bulk string,
  and array frames; verified end-to-end with `redis-cli` against the server in
  `internal/server` tests.
- `redis-cli -h redis` against shared Redis confirmed the standard response
  encodings for `+OK`, `-ERR ...`, `:<n>`, `$<n>` bulk strings, `$-1` nil bulks,
  `*<n>` arrays, and `*0` empty arrays.
- Parser accepts a leading `+` on integers (`:+7\r\n`); Redis RESP2 clients do
  not normally send this, and Redis command-level integer parsing behavior is a
  separate concern (see EXPIRE spec).
- `*-1` is accepted as a nil array but normalized to `*0` on re-serialization.
- No RESP3 or inline protocol support, matching the project non-goals.

## Acceptance criteria
- All five RESP2 value types parse from valid wire input and serialize back to
  the expected canonical bytes.
- Nil bulk, empty bulk, nil/empty array, negative integers, nested arrays, and
  binary payloads round-trip through writer + reader.
- Oversized bulk headers are rejected before allocating the claimed payload.
- Negative bulk/array lengths other than `-1` are rejected.
- Malformed CRLF, missing trailers, unknown prefixes, truncated inputs, and
  arbitrary fuzz input never panic; successful parses survive a round-trip.
- Lines larger than the default `bufio` buffer, including the exact 4096-byte
  boundary and one byte over, parse without error.
- Writer and reader have no dependency on command or storage packages.

## Tests
- `internal/protocol/resp2/reader_test.go`: `TestReadSimpleString`,
  `TestReadError`, `TestReadInteger`, `TestReadNegativeInteger`,
  `TestReadIntegerWithPlusSign`, `TestReadBulkString`, `TestReadNilBulkString`,
  `TestReadEmptyBulkString`, `TestReadArray`, `TestReadEmptyStreamReturnsEOF`,
  `TestReadTruncatedSimpleString`, `TestReadTruncatedBulkString`,
  `TestReadBulkStringMissingTrailingCRLF`, `TestReadUnknownPrefix`,
  `TestReadNegativeBulkLengthOtherThanMinusOne`,
  `TestReadArrayWithNestedArray`, `TestReadBulkDoesNotAllocateBeforeValidation`,
  `TestReadLongSimpleString`, `TestReadLineExactlyBufSize`,
  `TestReadLineJustOverBufSize`, `TestReadBulkWithLongHeader`.
- `internal/protocol/resp2/writer_test.go`: `TestWriteSimpleString`,
  `TestWriteError`, `TestWriteInteger`, `TestWriteBulkString`,
  `TestWriteNilBulkString`, `TestWriteEmptyBulkString`, `TestWriteArray`,
  `TestWriteEmptyArray`, `TestWriteToNoAllocs`, `TestRoundTrip`.
- `internal/protocol/resp2/reader_fuzz_test.go`: `FuzzReadValue` (no panics;
  successful parse must survive write + re-read with deep-equal values).
- `internal/protocol/resp2/bench_test.go`: `BenchmarkWriteSimpleString`,
  `BenchmarkWriteInteger`, `BenchmarkWriteBulkString`,
  `BenchmarkWriteArray`, `BenchmarkReadSimpleString`, `BenchmarkReadInteger`,
  `BenchmarkReadBulkString`, `BenchmarkReadArray`, `BenchmarkReadPipelined`,
  `BenchmarkRoundTripBulk`.

## Assumptions
- No explicit nesting depth limit or simple/error line length limit is deliberate
  for now; `ARCHITECTURE.md` lists this as a known hardening gap.
- The slow path for long lines is accepted behavior for this learning project.
- `BulkStringValue.Bytes()` / `ArrayValue.Items()` expose internal slices by
  design; callers must treat them as read-only.
- `*-1` and `*0` are considered equivalent in-memory arrays; preserving the nil
  array wire form was not required.
- The README statement that the parser costs roughly 30ns per command is a
  benchmark observation, not a correctness guarantee.
