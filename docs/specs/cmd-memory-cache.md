# Spec: Binary `cmd/memory-cache` (Flags, Wiring, Graceful Shutdown)

## Goal
Build a standalone server binary that parses flags, configures structured
logging, wires storage/registry/server, runs until an interrupt or SIGTERM, and
shuts down gracefully with a bounded timeout.

## Scope
- Entry point `cmd/memory-cache/main.go` with `main()` calling `run()` and
  exiting `1` on error after printing `fatal: <err>` to stderr.
- Flags:
  - `-addr` string, default `127.0.0.1:6379`, usage `TCP address to listen on`.
  - `-log-level` string, default `info`, usage `log level: debug, info, warn,
    error`.
- `parseLevel` accepts case-insensitive `debug`, `info`, `warn`, `error`;
  otherwise returns error (`Undefined log level`) causing run failure with
  `invalid -log-level %q: %w`.
- Logger: `slog.New` with `slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
  Level: level})`; set as default via `slog.SetDefault`.
- Wiring: `mapengine.New()` → `command.New(engine)` →
  `server.New(server.Config{Addr: *addr}, registry, logger)`.
- Start server in goroutine with buffered `serveErr := make(chan error, 1)`;
  select between `serveErr` and signal context.
- Signals: `signal.NotifyContext(context.Background(), os.Interrupt,
  syscall.SIGTERM)`.
- If server exits on its own before signal: non-nil error wrapped as
  `server: %w` returned; nil returns nil.
- On signal: log `shutdown signal received`; create
  `context.WithTimeout(context.Background(), 5*time.Second)`; call
  `srv.Shutdown(shutdownCtx)`; wrap error as `shutdown: %w`; then wait for
  `serveErr` and wrap non-nil as `server: %w`; return nil on clean stop.

## Non-goals
- Config files, environment variable overrides, hot reload, or subcommands.
- Version flag, build metadata, pprof HTTP endpoint, metrics endpoint.
- Custom banner, CLI help text beyond Go `flag` defaults, or shell completion.
- Daemonization, PID files, systemd unit generation, TLS flags.
- Automated tests in `cmd/memory-cache` (no `_test.go` files exist).
- Draining active client commands during shutdown (server closes connections).
- Windows signal behavior beyond standard Go support; SIGTERM/Interrupt only.

## Affected layers
- `cmd/memory-cache` — `main.go`: flag parsing, logger setup, dependency
  wiring, goroutine startup, signal handling, shutdown timeout, error wrapping.
- `internal/storage/mapengine` — `mapengine.New()` storage construction.
- `internal/command` — `command.New(engine)` registry construction.
- `internal/server` — `server.New`, `ListenAndServe`, `Shutdown`.
- No protocol/storage behavior changes; binary only composes layers.

## Behavior contract
- `main`: `run()` error → `fmt.Fprintln(os.Stderr, "fatal:", err)` →
  `os.Exit(1)`. Success exits 0 naturally.
- `run` executes in order:
  1. Define and parse flags with standard `flag.Parse()`.
  2. Parse log level; invalid value returns wrapped error before creating
     server/logger.
  3. Create logger writing to stderr with requested level; set default logger.
  4. Build mapengine, command registry, server config with `-addr`.
  5. Spawn goroutine sending `srv.ListenAndServe()` result into buffered
     channel.
  6. Register OS interrupt/SIGTERM signal context; select on server error vs
     signal.
  7. If server returns before signal: return error wrapped `server: %w`, or nil.
  8. On signal: log info `shutdown signal received`; create 5-second timeout
     context; call `Shutdown`; return `shutdown: %w` on failure; wait for
     goroutine result; return nil on clean nil result or `server: %w` otherwise.
- `defer stop()` for signal context and `defer cancel()` for shutdown context
  run because `run` returns normally rather than calling `os.Exit`.
- Log level error text: `parseLevel` returns error `"Undefined log level"` for
  unknown values; `run` wraps as `invalid -log-level "<value>": Undefined log
  level`. Case-insensitive matching uses `strings.ToLower`.
- Graceful shutdown bound: 5 seconds from `main`; if server `Shutdown` waits
  longer, context expiry error propagates.
- When bind fails, `ListenAndServe` returns `listen <addr>: <err>`, `run`
  wraps `server: listen ...`, `main` prints `fatal: server: listen ...` and
  exits 1.

## Redis compatibility
The binary is not a Redis command, but its externally observable interface was
verified against Redis clients:
- `go build -o memory-cache ./cmd/memory-cache` then
  `./memory-cache -addr 127.0.0.1:6379` is the README quickstart flow.
- Default address `127.0.0.1:6379` matches Redis default port on localhost.
- `redis-cli -p 6379` connects and runs GET/SET/DEL/EXISTS/EXPIRE/PERSIST/TTL/
  KEYS as documented in README.
- `redis-benchmark -p 6379 -t set,get ...` works; `CONFIG` warning is expected
  because `CONFIG` is unimplemented (README note).
- No Redis-compatible CLI flags (`--port`, `--bind`, `--daemonize`, config
  file) are supported; only `-addr` and `-log-level`.

## Acceptance criteria
- Binary builds with `go build ./cmd/memory-cache` and starts listening on the
  configured `-addr` (default `127.0.0.1:6379`).
- Invalid `-log-level` fails before binding with
  `fatal: invalid -log-level "<value>": Undefined log level` and exit code 1.
- Valid `-log-level` values `debug`, `info`, `warn`, `error` (any case) set the
  slog level.
- Clients can connect and execute implemented commands (manual and README
  quickstart).
- SIGINT/SIGTERM triggers graceful shutdown log and exits 0 when `Shutdown`
  succeeds within 5 seconds.
- Bind error (e.g., port already in use) reports error and exits 1.
- `go test -race ./...` and `go vet ./...` pass (note: `cmd/memory-cache` has
  no test files, reported as `[no test files]`).

## Tests
- No automated tests exist in `cmd/memory-cache` (no `_test.go` files).
- Indirectly exercised through manual verification:
  - `go build -o memory-cache ./cmd/memory-cache` and README quickstart
    redis-cli session.
  - `go test -race ./...` covers package compilation; output shows
    `cmd/memory-cache [no test files]`.
  - README performance section records `redis-benchmark` runs against the
    binary, including pipelining results.
- `internal/server/server_test.go` covers the underlying
  `ListenAndServe`/`Shutdown` contract that `main` relies on.

## Assumptions
- Absence of `main_test.go` is accepted for this learning project; validation is
  manual plus underlying server tests. This is noted as an information gap in
  the retrospective report.
- `parseLevel` error capitalization (`Undefined log level`) is current exact
  behavior though not idiomatic; documented rather than changed.
- `flag` package's default `-h`/`-help` behavior is accepted without custom
  usage.
- README flags section matches code: only `addr` and `log-level` are supported.
