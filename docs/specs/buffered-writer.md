# Spec: Buffered Writer and Explicit Flush Strategy

## Goal
Add a buffered output path per connection with a clear flush strategy so small
multi-part RESP responses are coalesced and pipelined replies can be flushed
efficiently without delaying interactive clients.

## Scope
- Wrap each connection's `net.Conn` in a configurable `bufio.Writer` (or
  equivalent bounded buffer) for RESP response serialization.
- Define explicit flush points:
  - flush before reading the next command when no complete/available command is
    already buffered in the input reader (interactive request/response mode);
  - for pipelined input already buffered, process available commands and flush
    according to a documented batching rule so responses are never left stuck
    while waiting for new input;
  - flush on connection close/shutdown/error best effort.
- Expose buffer size/config through server `Config` (and optional CLI flag)
  with documented default (for example 4–16 KiB); zero/negative invalid or
  documented default.
- Propagate write/flush errors identically to current write errors: log and
  close that connection without corrupting other clients.
- Ensure protocol errors and shutdown paths flush any error response that fits
  before closing where practical.

## Non-goals
- Asynchronous writer goroutines or unbounded response queues.
- Cross-connection batching, HTTP-like chunking, or RESP3 push messages.
- Reducing Write calls inside a single response encoder (separate
  `reduce-response-writes` feature; both may compose).
- Changing response bytes or command ordering.
- Compression/TLS or socket buffer tuning.

## Affected layers
- `internal/server` — per-connection buffered writer creation, flush timing in
  `handleConn`, buffer-size config/validation, error handling and logging.
- `internal/protocol/resp2` — writer continues to serialize to an `io.Writer`
  (no protocol change); tests may use `bufio.Writer`.
- `cmd/memory-cache` — optional buffer-size flag/config wiring.
- `internal/server` tests for flush semantics and pipelining.

## Behavior contract
- Every complete response is flushed to the socket before the server blocks
  waiting for the next command from an interactive client; no response is held
  indefinitely waiting for buffer fill.
- For pipelined commands already available in the buffered input, responses may
  accumulate up to buffer capacity and are flushed before the handler blocks for
  more input or before returning to client on close; clients receive complete,
  ordered RESP responses.
- Response bytes and ordering are identical to unbuffered behavior for all
  commands, including large bulk values and arrays.
- If buffer fills during serialization, underlying `Write` flushes automatically;
  partial write/flush errors cause connection close and are logged.
- Explicit final flush error on connection close is handled without panic;
  server continues serving other connections and shutdown completes.
- Buffer size configuration is bounded/validated; default does not increase
  per-connection memory unreasonably.
- Existing protocol-error path still sends its RESP error before close (flush
  performed).

## Redis compatibility
Internal buffering does not alter RESP2 wire framing, command semantics, or
pipelined ordering; shared Redis probe behavior remains identical. Standard
`redis-cli` interactive and pipelined clients continue to work. Performance
measurements with `redis-benchmark -P 1` and `-P 16` are compared separately in
`benchmark-matrix`.

## Acceptance criteria
- A counting writer/connection test shows multiple serialization writes per
  response are coalesced and interactive response is flushed before next read.
- Pipelined batch of commands produces all ordered replies with final flush
  even when input remains buffered.
- Large responses exceeding buffer size complete correctly with multiple
  underlying writes.
- Write/flush failures close only the affected connection and are logged;
  concurrent clients unaffected.
- Config validation/default behavior tested; existing server tests pass.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: `internal/server/server_test.go`
  (`TestSetGetRoundTrip`, `TestPipelinedCommands`, protocol error, wrong args),
  `internal/protocol/resp2/writer_test.go` serialization byte tests.
- Planned new tests: flush-before-blocking interactive test, pipelined batch
  flush test, buffer-overflow/large response test, injected writer error/flush
  error tests, counting underlying writes, config validation, concurrent
  clients/shutdown with buffering, wire compatibility tests.

## Assumptions
- `bufio.Writer` or a small bounded equivalent suffices; exact default size is
  a documented implementation choice.
- Flush timing can inspect `bufio.Reader.Buffered()` (or equivalent) to detect
  already-available pipelined commands without changing command parsing.
- This feature is planned and not yet implemented.
