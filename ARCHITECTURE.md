# Architecture working notes

Project snapshot as of 2026-12-10, base commit `a867ae8` plus the ongoing
migration of keys to `[]byte`.

This is an implementation-oriented map of the project. `README.md` describes
the product and user-facing commands; this file records the code structure,
invariants, and areas that matter for further work.

Collaboration rules are defined in `AGENTS.md`.

## 1. Purpose

`memory_cache_go` is an educational Redis-like in-memory key-value server in
Go. The server accepts TCP connections, parses RESP2, executes a small set of
commands, and stores byte values in a single mutex-protected map.

Currently supported:

- `GET key`
- `SET key value`
- `DEL key`
- `EXPIRE key seconds`

## 2. Components and dependencies

```text
cmd/memory-cache
  ├── internal/server
  │     ├── internal/command
  │     │     ├── internal/intparse
  │     │     ├── internal/protocol/resp2
  │     │     └── internal/storage
  │     └── internal/protocol/resp2
  │           └── internal/intparse
  └── internal/storage/mapengine

internal/intparse           — parses decimal integers directly from bytes
internal/glob               — Redis-style byte pattern matching
internal/storage            — Engine interface
internal/storage/mapengine  — the only Engine implementation
internal/storage/storagetest — shared contract suite for Engine
```

Dependency direction:

```text
main -> server + command + mapengine
server -> command + resp2
command -> storage + resp2 + intparse
resp2 -> intparse
mapengine -> standard library only; Engine is satisfied structurally
```

`server` is the only place where networking, protocol, commands, and storage
meet. Lower layers do not import upper layers; there are no import cycles.

## 3. Package roles

| Path | Responsibility |
| --- | --- |
| `cmd/memory-cache/main.go` | Flags, logger, manual dependency wiring, startup and graceful shutdown |
| `internal/server` | TCP listener, one goroutine per connection, RESP2 request-to-command conversion, response sending |
| `internal/command` | Case-insensitive registry and `GET`/`SET`/`DEL`/`EXPIRE` handlers; argument validation |
| `internal/protocol/resp2` | RESP2 parser and serializer; knows nothing about commands or TCP |
| `internal/intparse` | Allocation-free parsing of decimal signed integers from `[]byte` |
| `internal/glob` | Redis-compatible byte matcher for `*`, `?`, character classes, and escaping |
| `internal/storage` | Minimal `Engine` interface |
| `internal/storage/mapengine` | `map[string]entry` under `sync.RWMutex`, TTL, byte keys, and defensive copying |
| `internal/storage/storagetest` | Reusable contract tests for future `Engine` implementations |

## 4. Application assembly

`main.run` performs wiring manually:

```text
mapengine.New()
    -> command.New(engine)
    -> server.New(config, registry, logger)
    -> server.ListenAndServe() in goroutine
```

Flags:

- `-addr`, default `127.0.0.1:6379`;
- `-log-level`: `debug`, `info`, `warn`, `error`.

The logger is passed to server explicitly, although it is also additionally
set as the default `slog.Logger`.

## 5. Request path

```text
TCP bytes
  -> resp2.Reader.ReadValue()
  -> server.toCommand()
  -> command.Registry.Dispatch()
  -> storage.Engine
  -> resp2.Value
  -> resp2.Writer.WriteValue()
  -> TCP bytes
```

Per connection:

1. `server.handleConn` creates one `resp2.Reader` and one `resp2.Writer`.
2. The loop reads one top-level RESP2 value.
3. `toCommand` requires an array, a non-empty first bulk string, and only bulk
   strings among arguments.
4. The command name is uppercased in the registry.
5. The handler synchronously calls storage and returns a `resp2.Value`.
6. The response is immediately written to `net.Conn`.

Commands within one connection execute strictly sequentially. Concurrency
arises between different clients, but storage operations are serialized by the
shared mutex.

## 6. Error handling and connection lifecycle

There are three distinct error classes:

1. **Command error** — unknown command, wrong number of arguments, or a value
   that does not parse as an integer for `EXPIRE`. A RESP error is returned and
   the connection stays open.
2. **Request structure error** — the top-level RESP value is not an array, the
   array is empty, or an argument is not a bulk string. The server sends a RESP
   error and closes the connection because the subsequent stream may be out of
   sync.
3. **RESP2 read/parse error** (EOF, malformed length, bad CRLF, etc.). For EOF
   and shutdown closure, the connection simply terminates; for other errors, a
   warning is logged and the connection is closed without a RESP response.

## 7. Storage data model

`MapEngine` contains:

```go
type entry struct {
    expiresAt time.Time
    value     []byte
}

type MapEngine struct {
    data map[string]entry
    mu   sync.RWMutex
}
```

The storage layer accepts keys as `[]byte`, while the inner map uses `string`.
The short-lived conversion for `Get`/`Del` must not copy the key; `Set` stores
a string copy because the map must own the key.

Semantics:

- `Set` replaces the value entirely and thereby clears the old TTL.
- `Get` returns a copy of the value; a missing key yields `ok=false`.
- `Del` removes physically present keys and returns their count, even if the
  TTL has already expired.
- `Expire` sets the absolute `expiresAt = clock.Now() + ttl` using the
  `MapEngine`'s injected `storage.Clock` (a `storage.SystemClock` by default).
- `Expire` with `ttl <= 0` logically makes the key expired; physical removal
  happens lazily on the next `Get`/`Expire`.
- `Len` returns the physical record count and may include lazily expired keys.
- TTL is checked only in `Get` and `Expire`; there is no background reaper.

Defensive copying is part of the contract:

- `Set` copies the input key by storing its string representation;
- `Set` copies the input value `[]byte`;
- `Get` copies the stored value `[]byte`.

Therefore, modifying the original or returned slice on the caller side does
not change cache state. This increases the cost of `GET` and `SET` but
eliminates hidden sharing of mutable memory.

## 8. Concurrency

`MapEngine` uses a single `sync.RWMutex`:

- reads (`Get`, `Len`) run under `RLock`;
- mutations (`Set`, `Del`, `Expire`) run under `Lock`;
- after the TTL check, the value is copied after releasing `RLock`.

The latter is safe because the stored `value` is never mutated in place: a
`Set` replaces the entire `entry`. On expiry, `Get` re-checks the entry under
the write lock so it does not delete a newer value installed between the
initial read and the deletion.

`command.Registry` is created once and never modified afterwards. Therefore,
concurrent `Dispatch` calls are safe provided the `storage.Engine`
implementation is thread-safe.

## 9. RESP2

Supported:

- simple string: `+...`;
- error: `-...`;
- integer: `:...`;
- bulk string: `$...`, including `$-1` and `$0`;
- array: `*...`, including nested arrays.

Parser limits:

- bulk string no larger than `512 MiB`;
- array no larger than `1_048_576` elements;
- negative lengths other than `-1` are rejected;
- CRLF and integer overflow are checked;
- long strings are handled through the `bufio.Reader` slow path.

The writer is not a buffered writer: `WriteValue` writes directly to the
underlying `io.Writer`/`net.Conn`, and a bulk string may perform several
sequential `Write` calls. There is no separate application-level flush.

The parser does not impose an explicit nesting depth limit for arrays or a
length limit for simple/error strings. This matters when hardening against
misbehaving clients.

## 10. Server lifecycle

`server.New` creates its own cancellable context but does not open the port.
The listener is created in `ListenAndServe`, so bind errors are returned from
that call.

Shutdown:

1. closes the listener;
2. cancels the server context;
3. each connection's watchdog closes its `net.Conn`;
4. the `WaitGroup` waits for connection goroutines to finish;
5. the wait is bounded by the passed context.

This stops accepting connections and closes active connections, but does not
let clients finish already-sent commands before a natural close. The main
binary allows up to 5 seconds for shutdown.

## 11. Testing strategy

- `internal/command`: table of command behavior and RESP responses.
- `internal/intparse`: integral type boundaries, syntax errors, fuzz,
  allocation-free and benchmark checks.
- `internal/glob`: Redis-compatible patterns, malformed classes, binary keys,
  fuzz, allocation-free and benchmark checks.
- `internal/protocol/resp2`: unit tests, round-trip, fuzz for absence of panics
  and correct round-trip, benchmarks.
- `internal/storage/storagetest`: shared contract for any `Engine`
  implementation.
- `internal/storage/mapengine`: concurrency, fuzz invariants, benchmarks,
  defensive-copy checks.
- `internal/server`: real TCP, pipelining, protocol errors, concurrent
  clients, and shutdown.

Checks at snapshot time:

```text
go test -race ./...  # passes
go vet ./...         # passes
```

## 12. Where to add changes

- New command: handler in `internal/command`, registration in `Registry`,
  RESP/command/server tests.
- Protocol change: `internal/protocol/resp2`; the command layer must not know
  about TCP.
- New storage implementation: implement `storage.Engine` and run
  `storagetest.RunContractTestsWithClock` (clock-injectable) or
  `storagetest.RunContractTests` (real-clock fallback).
- Sharding/eviction/active TTL: a separate layer or a new `Engine`
  implementation, then wiring in `main`.
- Metrics, authentication, RESP3, persistence, and pub/sub are not present.

## 13. Current limitations and pitfalls

- One map and one RWMutex for the entire store; writes are globally
  serialized.
- No eviction, cache size limit, persistence, or sharding.
- No active TTL reaper; expired but unqueried records remain in the map.
- `DEL` and `Len` do not filter lazily expired records.
- `EXPIRE` on a physically present but already expired key deletes the record
  and returns `1`.
- Top-level Redis inline protocol is not supported: an array of bulk strings is
  required.
- `PING`, `TTL`, `PERSIST`, `EXISTS`, `KEYS`, transactions, and pub/sub are not
  implemented.
- No application-level output buffering; pipelining benchmarks rely on TCP
  behavior and sequential request processing.
- No separate limit on RESP array nesting depth or simple string length.
- A found value is copied at the storage boundary, and the bulk payload is also
  allocated by the parser.

## 14. Collaboration format

The project is also educational: the goal is not only a working feature, but
also practicing Go, architectural thinking, and testing.

For each new feature we use the following cycle:

1. Discuss behavior, limitations, and architectural impact.
2. Agree on the solution and the scope of changes.
3. Codex proposes a minimal skeleton: files, types, interfaces, and signatures.
4. Codex writes tests describing the expected contract.
5. The user writes the implementation themselves.
6. Codex reviews, explains mistakes, and helps with debugging.

By default, Codex does not write production code bodies for the user. An
explicit request is required for that. The skeleton and tests may intentionally
remain red until the user's implementation is complete.
