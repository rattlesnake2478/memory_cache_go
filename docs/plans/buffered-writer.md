# Implementation Plan: Buffered Writer and Explicit Flush Strategy

## Slice 1: Per-connection buffered writer and flush points
**Goal:** Wrap connection output in a bounded buffered writer and implement
interactive/pipelined flush rules without changing response bytes.
**Files:** [MODIFY] `internal/server/server.go` — buffer config, create buffered
writer in `handleConn`, flush before blocking on next input and on close/error;
[CREATE] `internal/server/buffered_writer_test.go` — counting writer/flush and
pipelining tests.
**Test contract:** Tests assert interactive response flushes before next read,
pipelined responses flush in order, large responses work, and output bytes are
identical to unbuffered path.
**Status:** PLANNED (not yet implemented)

## Slice 2: Error handling and configuration
**Goal:** Handle write/flush errors consistently, validate buffer-size config,
and optionally expose CLI configuration.
**Files:** [MODIFY] `internal/server/server.go` — flush error logging/close
paths, config validation; [MODIFY] `cmd/memory-cache/main.go` — optional flag
wiring; [MODIFY] `internal/server/server_test.go` — error/shutdown tests.
**Test contract:** Injected write/flush errors close only that connection;
invalid buffer config rejected; shutdown with pending buffers flushes best
effort and completes; race detector clean.
**Status:** PLANNED (not yet implemented)

## Slice 3: Benchmarks and integration with write optimization
**Goal:** Measure syscall/write reduction and ensure compatibility with
`reduce-response-writes` and timeouts.
**Files:** [MODIFY] `internal/server` tests/benchmarks or new bench file;
[MODIFY] docs — note buffer default/flush behavior.
**Test contract:** Benchmarks show reduced underlying writes; `redis-benchmark`
P1/P16 sanity runs pass; no >10% regression for existing flows.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing server/connection loop and RESP writer.
- `reduce-response-writes` composes with buffering but can land independently.
- `server-timeouts` write deadlines coordinate with flush/write errors.
- `connection-limits` relies on bounded buffer behavior for slow clients.

## Verification
- `go test -race ./...` and `go vet ./...`.
- TCP wire tests for interactive/pipelined/large responses.
- `redis-cli` and `redis-benchmark -P 1/-P 16` sanity checks against server.
- Shared Redis probes confirm unchanged command replies.
