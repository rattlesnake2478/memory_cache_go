# Spec: Connection Limits and Slow-Client Protection

## Goal
Bound server resource usage by limiting the number of active client connections
and protecting the server from slow clients that do not read responses or send
commands slowly.

## Scope
- Configurable maximum concurrent connections (zero/unlimited or a documented
  default); apply a hard cap enforced at accept/handler start.
- When at capacity: stop accepting new work without blocking existing clients or
  leaking accepted sockets; new connections are closed promptly (optionally
  after a best-effort error reply) so the accept loop remains healthy.
- Track active connection count safely; decrement on every close/error path and
  during shutdown.
- Slow-client protection:
  - bounded resources per connection (no unbounded response buffering/queues);
  - write deadline/timeout for clients that do not drain responses (reusing
    server write timeout behavior);
  - requests are processed sequentially per connection so a slow reader cannot
    create unbounded in-flight responses in this synchronous design;
  - oversized/slow inputs are bounded by read deadlines and RESP limits.
- Log rejected/over-limit and timed-out slow connections at an appropriate
  level; expose rejections to future metrics if metrics layer exists.
- Shutdown still releases all connections and waitgroup counts cleanly.

## Non-goals
- Per-IP rate limiting, bans, authentication, or TLS.
- Asynchronous response queues or full backpressure rewrite of the synchronous
  per-connection loop.
- Connection pooling, proxy protocol, unix sockets, or cluster routing.
- Changing RESP framing/command semantics.
- Implementing write timeouts from scratch (shared with `server-timeouts`) or
  buffer strategy (`buffered-writer`).

## Affected layers
- `internal/server` — `Config` connection cap/timeout settings, accept-loop
  capacity gate, per-connection accounting/cleanup, slow-client write deadline
  integration, logging.
- `cmd/memory-cache` — optional flags/config wiring for max connections and
  related timeout.
- Future metrics (`connection-command-metrics`) can count rejected connections.
- No storage/command behavior changes.

## Behavior contract
- Active connection count increments only after a connection is accepted and
  admitted, and decrements exactly once when handler exits (clean close,
  parse error, timeout, shutdown, rejection cleanup).
- At cap, newly accepted connections either receive a best-effort RESP error
  and are closed immediately or are closed immediately (documented behavior);
  the accept loop does not stop permanently and resumes normally when slots
  free.
- Existing connections are never evicted merely to admit new ones unless an
  explicit policy is documented (default: reject new).
- Slow client that stops reading a response triggers write timeout/connection
  close within the configured deadline; server remains responsive to other
  clients and shutdown.
- Slow client sending a partial command is handled by read deadline/RESP limits
  without holding server-wide locks.
- No goroutine or waitgroup leaks under rejection bursts, connect/disconnect
  churn, or concurrent shutdown.
- Config validation rejects negative max connections; zero means unlimited or
  documented default consistently.

## Redis compatibility
Redis has `maxclients` and closes/rejects clients beyond the limit with an
error; this feature provides analogous resource protection without introducing
new command semantics. RESP2 responses and shared Redis probes for normal
commands remain identical. Rejected clients are outside normal command flow;
exact rejection text need not match Redis unless explicitly tested.

## Acceptance criteria
- With max connections set to N, exactly up to N clients are served
  concurrently; the (N+1)th is rejected/closed promptly.
- After one admitted client disconnects, a new client is admitted.
- Connection count returns to zero after churn, timeouts, and shutdown; race
  detector and leak tests pass.
- A client that stops reading a large response is disconnected by write
  deadline without blocking other clients or shutdown.
- Partial/slow request input is bounded by server deadlines/limits.
- Existing server tests pass with limits disabled/default.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: `internal/server/server_test.go`
  (`TestConcurrentClients`, `TestGracefulShutdown`,
  `TestListenAndServeReturnsNilOnShutdown`, protocol error and pipelining
  tests), server timeout tests (planned), RESP limits tests (planned).
- Planned new tests: cap enforcement at N/N+1, slot reuse after disconnect,
  rejection while concurrent clients run, slow reader/write-timeout test,
  shutdown during rejection burst, accounting race test, leak check, config
  validation.

## Assumptions
- The server uses a synchronous per-connection loop; limiting accepted
  connections plus write/read deadlines is sufficient initial slow-client
  protection without a new async queue.
- Rejection behavior (best-effort RESP error vs immediate close) is chosen
  during implementation and documented; tests assert prompt close and slot
  release.
- Max connections config is exposed through `server.Config` and optionally CLI
  flags consistent with existing config style.
- This feature is planned and not yet implemented.
