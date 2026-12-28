# Implementation Plan: RESP2 Protocol

## Slice 1: Typed values and RESP2 serializer
**Goal:** Define `Value` and concrete types with constructors/accessors and emit
canonical RESP2 bytes for simple strings, errors, integers, bulk strings, and
arrays (including nil bulk and empty collections).
**Files:** [CREATE] `internal/protocol/resp2/value.go` — types, `WriteTo`,
constructors, getters; [CREATE] `internal/protocol/resp2/writer.go` — `Writer`
wrapper; [CREATE] `internal/protocol/resp2/writer_test.go` — byte-exact output,
round-trip, allocation log tests.
**Test contract:** `TestWriteSimpleString`, `TestWriteError`, `TestWriteInteger`,
`TestWriteBulkString`, `TestWriteNilBulkString`, `TestWriteEmptyBulkString`,
`TestWriteArray`, `TestWriteEmptyArray`, `TestWriteToNoAllocs`, `TestRoundTrip`.
**Status:** DONE (already implemented)

## Slice 2: RESP2 reader with validation and limits
**Goal:** Parse one RESP2 value at a time from `io.Reader`, supporting all five
types, nested arrays, nil/empty bulk distinction, CRLF validation, long-line
slow path, and allocation-safe size limits.
**Files:** [CREATE] `internal/protocol/resp2/reader.go` — `Reader`,
`ReadValue`, line/CRLF/int/bulk/array helpers, limits; [CREATE]
`internal/protocol/resp2/reader_test.go` — unit tests for values, errors,
limits, long lines, nested arrays.
**Test contract:** All `TestRead*` tests in `reader_test.go`, including
`TestReadBulkDoesNotAllocateBeforeValidation`,
`TestReadNegativeBulkLengthOtherThanMinusOne`, `TestReadLineExactlyBufSize`,
`TestReadLineJustOverBufSize`, `TestReadArrayWithNestedArray`.
**Status:** DONE (already implemented)

## Slice 3: Fuzzing and benchmarks
**Goal:** Prove parser robustness against arbitrary bytes and round-trip
stability; measure serialization/parsing/pipelining cost.
**Files:** [CREATE] `internal/protocol/resp2/reader_fuzz_test.go` —
`FuzzReadValue`; [CREATE] `internal/protocol/resp2/bench_test.go` — write,
read, pipelined, round-trip benchmarks.
**Test contract:** `FuzzReadValue` no panics and parse→write→reparse equality;
benchmarks `BenchmarkWrite*`, `BenchmarkRead*`, `BenchmarkReadPipelined`,
`BenchmarkRoundTripBulk` run clean.
**Status:** DONE (already implemented)

## Slice 4: Allocation-free integer header parsing integration
**Goal:** Replace local integer parsing in the reader with `internal/intparse`
so RESP headers/values share allocation-free parsing while preserving error
semantics.
**Files:** [MODIFY] `internal/protocol/resp2/reader.go` — `readInt` calls
`intparse.ParseInt64`; [MODIFY] `internal/protocol/resp2/reader_test.go` —
integer sign coverage; [CREATE] `internal/intparse` (separate plan) used as
dependency.
**Test contract:** `TestReadInteger`, `TestReadNegativeInteger`,
`TestReadIntegerWithPlusSign`, `FuzzReadValue`, benchmarks continue passing.
**Status:** DONE (already implemented)

## Dependencies
- Slice 2 depends on Slice 1 (`Value` constructors/types).
- Slice 3 depends on Slices 1–2.
- Slice 4 depends on `internal/intparse` `ParseInt64` plan and Slice 2.
- Server and command plans depend on this plan's `Reader`/`Writer`/values.

## Verification
- `go test -race ./...` passes (protocol package included).
- `go vet ./...` passes.
- `go test -fuzz=FuzzReadValue -fuzztime=30s ./internal/protocol/resp2`
  documented in README.
- `go test -bench=. -benchmem -run=^$ ./internal/protocol/resp2` measures parser
  and writer; README notes ~30ns per command parser cost and that network is
  the bottleneck.
- End-to-end standard RESP framing confirmed with `redis-cli` against the server
  in server tests.
