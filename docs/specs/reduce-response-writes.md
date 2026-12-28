# Spec: Reduce Write Calls per Response

## Goal
Lower the number of socket write syscalls used to send a RESP response,
especially for bulk strings and arrays, without changing wire bytes or
introducing excessive copying for large payloads.

## Scope
- Optimize `resp2` response encoding/writing so a simple response is emitted
  with as few `Write` calls as possible:
  - integer/simple string/error values: format and write as one contiguous
    frame where small;
  - bulk strings: coalesce small header/payload/trailer into a single bounded
    write; for large payloads use scatter/gather (`net.Buffers`/`writev`) or a
    buffered writer path to avoid copying the full payload while minimizing
    syscalls;
  - arrays: serialize elements with a buffered/coalesced strategy so common
    arrays do not issue separate writes for every header/element while still
    preserving streaming behavior for large contents.
- Integrate cleanly with server buffered-writer feature and RESP value
  representation changes; no duplicate buffering that defeats the optimization.
- Provide instrumentation in tests (counting `io.Writer`) proving write-call
  reduction and memory-bounded behavior for large values.
- Preserve error propagation semantics: partial writes/errors return correct
  counts/errors and close connection at server layer.

## Non-goals
- Changing RESP2 framing, response bytes, or command semantics.
- Application-level pipelining protocol changes or asynchronous writes.
- Always buffering entire huge responses in memory (must handle large payloads
  without excessive copying).
- OS/socket option tuning (`TCP_NODELAY`, send buffers).
- Replacing `bufio.Writer` policy (separate `buffered-writer` feature); this
  feature optimizes the encoder's own write behavior.

## Affected layers
- `internal/protocol/resp2` — `Writer`/`Value.WriteTo` serialization paths,
  possible buffering/`net.Buffers` use, error handling, benchmarks/tests.
- `internal/server` — may pass connection/buffered writer appropriately and
  handle flush/write errors; no command changes.
- `internal/command` handlers return values unchanged; arrays of bulk strings
  benefit automatically.

## Behavior contract
- Wire output is byte-for-byte identical for all value types, including empty
  strings, nil bulk, empty arrays, nested arrays, negative integers, and binary
  payloads.
- For small simple/error/integer/bulk/array responses, underlying writes occur
  in a single call where practical.
- For large bulk strings (larger than a configured threshold), implementation
  avoids copying the entire payload into a contiguous scratch buffer if using
  scatter/gather or streams header/body/trailer with bounded memory; resulting
  bytes/order identical.
- Write errors propagate with accurate behavior; server closes/logs as today.
- Counting-writer tests demonstrate call reduction versus baseline (for example
  bulk string baseline currently performs three writes: header, body, trailer).
- No >10% regression on protocol/server benchmarks; large payload allocations
  do not grow unbounded with payload size.

## Redis compatibility
No protocol change; clients see identical RESP bytes and ordering. Pipelining
and `redis-cli` behavior unchanged. Benchmark comparisons with `-P 1/-P 16`
remain compatible and are measured under `benchmark-matrix`.

## Acceptance criteria
- Counting-writer tests show simple/error/integer/small-bulk outputs use at most
  one underlying write (or documented minimal calls), and arrays use coalesced
  writes rather than per-header/per-element calls.
- Large bulk/array responses preserve exact bytes and bounded memory behavior.
- Error paths still surface partial write errors; existing writer/server tests
  pass.
- Benchmarks show reduced write calls and no >10% CPU/allocation regression.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: `internal/protocol/resp2/writer_test.go`
  (`TestWrite*`, `TestWriteToNoAllocs`, `TestRoundTrip`),
  `internal/protocol/resp2/bench_test.go`, `internal/server/server_test.go`
  round-trip/pipelining/large value coverage.
- Planned new tests: counting-writer call-count assertions for each value type,
  large payload memory/write behavior, partial-write/error propagation, array
  nested/binary byte parity, integration with buffered writer, benchmark of
  writes per response.

## Assumptions
- `net.Buffers.WriteTo` or a small scratch buffer strategy is acceptable;
  exact threshold for large-payload path is an implementation detail tested for
  bounded memory.
- Existing `BulkString` WriteTo currently does separate header/body/trailer
  writes, providing an obvious baseline optimization target.
- `buffered-writer` may be implemented before or after; this feature must
  compose without flushing every internal piece.
- This feature is planned and not yet implemented.
