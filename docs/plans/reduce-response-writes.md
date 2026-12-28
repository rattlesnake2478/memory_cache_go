# Implementation Plan: Reduce Write Calls per Response

## Slice 1: Optimize primitive RESP value writes
**Goal:** Serialize simple strings, errors, integers, and bulk strings using
minimal writes, coalescing small frames and avoiding full payload copies for
large bulk values.
**Files:** [MODIFY] `internal/protocol/resp2/value.go` and/or `writer.go` —
direct encoding, scratch buffers/scatter-gather strategy, exact error handling;
[CREATE/MODIFY] `internal/protocol/resp2/writer_test.go` — counting writer
tests for call counts and byte parity; [MODIFY] `bench_test.go` — write-call/
allocation benchmarks.
**Test contract:** Counting-writer tests prove reduced calls for primitives and
small bulk; large bulk identical bytes with bounded copy; partial-write errors
propagate; existing writer tests/fuzz pass.
**Status:** PLANNED (not yet implemented)

## Slice 2: Array coalescing and buffered writer integration
**Goal:** Coalesce array response writes without per-element syscalls while
preserving nested array correctness and composability with server buffering.
**Files:** [MODIFY] `internal/protocol/resp2/value.go`/`writer.go` — array
serialization strategy; [MODIFY] `internal/protocol/resp2/writer_test.go` —
nested/binary/empty array call-count/byte tests; [MODIFY]
`internal/server/server.go` — ensure writer/flush interaction; [MODIFY]
`internal/server/server_test.go` — wire large/array responses.
**Test contract:** Arrays emit coalesced writes, exact RESP parity, large
payload memory bounded, server pipelined responses intact.
**Status:** PLANNED (not yet implemented)

## Slice 3: Integration verification and benchmarks
**Goal:** Confirm improvements compose with `buffered-writer` and RESP
representation changes, update docs/benchmarks.
**Files:** [MODIFY] `internal/protocol/resp2/bench_test.go` and server
benchmarks — write-call/throughput measurements; [MODIFY] docs — findings.
**Test contract:** Benchmark/benchstat shows call-count reduction and no >10%
regression; `redis-benchmark` sanity runs pass; race/vet clean.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `cpu-allocation-profiling` identifies write/allocation costs.
- `reduce-intermediate-conversions` and `resp-dispatch-optimization` touch
  writer/value code; coordinate changes.
- `buffered-writer` composes at server layer; either order is possible but
  tests must cover combined behavior.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Counting-writer unit tests and byte-exact tests.
- Benchmarks compare writes/op and allocations; no >10% regression.
- Shared Redis probes and `redis-cli` wire behavior unchanged.
