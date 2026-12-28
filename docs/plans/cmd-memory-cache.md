# Implementation Plan: Binary `cmd/memory-cache`

## Slice 1: Flags, logger, and dependency wiring
**Goal:** Provide binary entry point with `-addr` and `-log-level` flags, slog
text logger on stderr, case-insensitive log level validation, and wiring
mapengine -> command registry -> server; run server in goroutine and surface
startup/serve errors through `main` exit code.
**Files:** [CREATE] `cmd/memory-cache/main.go` — `main`, `run`, `parseLevel`,
flag parsing, logger, wiring, `serveErr` goroutine, server error handling.
**Test contract:** No automated test file; validated by `go build
./cmd/memory-cache`, starting binary with default/`-addr`, connecting with
`redis-cli`, and observing invalid `-log-level` exits non-zero with fatal error.
**Status:** DONE (already implemented)

## Slice 2: Signal handling and graceful shutdown
**Goal:** Listen for `os.Interrupt`/SIGTERM via `signal.NotifyContext`, log
shutdown signal, call `srv.Shutdown` with 5-second timeout, wait for
`ListenAndServe` to return, propagate errors as `shutdown: %w` / `server: %w`.
**Files:** [MODIFY] `cmd/memory-cache/main.go` — signal context, shutdown
timeout, error wrapping, deferred cancel/stop; [DEPENDS ON]
`internal/server` shutdown slice.
**Test contract:** Underlying shutdown contract covered by
`TestGracefulShutdown` and `TestListenAndServeReturnsNilOnShutdown` in
`internal/server/server_test.go`; binary behavior checked manually (signal
process, observe clean exit 0 and info log).
**Status:** DONE (already implemented)

## Slice 3: Documentation and end-to-end benchmark validation
**Goal:** Document quick start, flags, architecture, and performance; validate
binary against standard Redis clients and benchmarks.
**Files:** [MODIFY] `README.md` — Quick Start, Commands, Flags,
Architecture, Performance, Testing (existing project docs); no production code
changes in this slice.
**Test contract:** README quickstart commands run successfully; `go test -race
./...` and `go vet ./...` pass; `redis-benchmark` results recorded with and
without pipelining.
**Status:** DONE (already implemented)

## Dependencies
- Slice 1 depends on `storage-engine`, command registry (`GET`/`SET`/`DEL`/
  `EXPIRE` initially), and `tcp-server`.
- Slice 2 depends on Slice 1 and server graceful shutdown plan.
- Slice 3 depends on Slices 1–3 and completed command milestones.

## Verification
- `go build -o memory-cache ./cmd/memory-cache` builds.
- `go test -race ./...` passes with output
  `cmd/memory-cache [no test files]`.
- `go vet ./...` passes.
- Manual `redis-cli -p 6379` session matches README quickstart outputs.
- `redis-benchmark -p 6379 -t set,get -n 100000 -q` and `-P 16` produce
  README-recorded throughput numbers on the author's machine (machine-specific,
  not gated in tests); `WARNING: Could not fetch server CONFIG` is expected
  because `CONFIG` is unimplemented.
