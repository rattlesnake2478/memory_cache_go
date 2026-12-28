# memory_cache_go

An in-memory key-value store written in Go, inspired by Redis. 

This is a learning project. The goal is to practice systems programming: 
concurrency, network protocols, layered architecture, and benchmarking. 
It is not production-ready and does not aim to be.

## Features

Currently implemented:
- **Commands:** `GET`, `SET`, `DEL`, `EXISTS`, `EXPIRE`, `PERSIST`, `TTL`,
  `KEYS` (RESP2 protocol)
- **Storage:** thread-safe map with `sync.RWMutex`
- **Keys and values:** binary-safe `[]byte` data
- **TTL:** explicit expiration, lazy cleanup, `TTL` and `PERSIST`
- **Patterns:** Redis-style `KEYS` matching with `*`, `?`, character classes,
  ranges, negation, and escaping
- **Protocol:** hand-written RESP2 parser and serializer
- **Compatibility:** works with standard `redis-cli`

Not implemented (yet):
- Active TTL reaper (expired keys are cleaned lazily)
- `PING`, `TYPE`, and `SCAN` commands
- `SET` modifiers such as `EX`, `NX`, and `XX`
- Sharding (single map for now)
- Persistence, eviction, and memory limits
- RESP3, transactions, pub/sub, and authentication

## Quick Start

Build and run:
```bash
go build -o memory-cache ./cmd/memory-cache
./memory-cache -addr 127.0.0.1:6379
```

In another terminal, connect with redis-cli:

```bash
$ redis-cli -p 6379
127.0.0.1:6379> SET foo bar
OK
127.0.0.1:6379> GET foo
"bar"
127.0.0.1:6379> EXISTS foo missing
(integer) 1
127.0.0.1:6379> EXPIRE foo 10
(integer) 1
127.0.0.1:6379> TTL foo
(integer) 10
127.0.0.1:6379> PERSIST foo
(integer) 1
127.0.0.1:6379> TTL foo
(integer) -1
127.0.0.1:6379> KEYS foo*
1) "foo"
127.0.0.1:6379> DEL foo
(integer) 1
```

## Commands

| Command | Response |
| --- | --- |
| `GET key` | Bulk string value or nil |
| `SET key value` | `OK`; clears any existing TTL |
| `DEL key [key ...]` | Number of removed keys |
| `EXISTS key [key ...]` | Number of live keys, counting repeated arguments |
| `EXPIRE key seconds` | `1` if TTL was set, `0` if the key is missing |
| `PERSIST key` | `1` if TTL was removed, otherwise `0` |
| `TTL key` | Remaining seconds, `-1` without TTL, `-2` if missing/expired |
| `KEYS pattern` | Array of matching live keys |

`KEYS` scans the entire map in O(N) time. It is useful for local development and
small datasets, but not suitable as a production key-discovery mechanism.

## Flags

- `addr` — TCP address to listen on (default `127.0.0.1:6379`)

- `log-level` — `debug`, `info`, `warn`, `error` (default `info`)

## Architecture

The project is split into layers. Each layer knows only about the one below it:

```
cmd/memory-cache/          — binary: flags, wiring, graceful shutdown
internal/server/           — TCP listener, connection lifecycle, dispatch
internal/command/          — command registry and handlers
internal/intparse          — allocation-free integer parsing from bytes
internal/glob              — Redis-compatible key pattern matching
internal/protocol/resp2    — RESP2 reader/writer (no knowledge of commands)
internal/storage/          — Engine interface and contract tests
internal/storage/mapengine — mapengine implementation (map + sync.RWMutex)
```

Why this split:

- protocol doesn't know what a "command" is — it just parses bytes into values.
- command doesn't know about TCP — it takes parsed arguments and returns a value.
- storage doesn't know about RESP — it stores binary keys and values.
- server is the only place where these worlds meet.

This makes every layer testable in isolation. The server is tested over real TCP; the protocol is tested with fuzzing; the storage is tested against a shared contract suite.

## Performance

Because the server is single-threaded per connection (one goroutine, like Redis), 
performance is bound by the network stack and OS, not by the parsing code.

Benchmarked on an Apple M1 Max (macOS), using `redis-benchmark` over localhost:
```bash
$ redis-benchmark -p 6379 -t set,get -n 100000 -q
SET: 96061.48 requests per second, p50=0.279 msec
GET: 86281.27 requests per second, p50=0.319 msec
```

The RESP2 parser itself takes ~30ns per command (see `go test -bench=. ./internal/protocol/resp2`), 
which is under 1% of the end-to-end time. Further optimization of the parser 
would not meaningfully improve throughput; the bottleneck is the network.

*Note: `redis-benchmark` prints `WARNING: Could not fetch server CONFIG` at startup. 
This is expected — the `CONFIG` command is not implemented, and the benchmark falls back 
to defaults.*

### Pipelining

With pipelining (`-P 16`, client sends 16 commands without waiting for replies):
```bash
$ redis-benchmark -p 6379 -t set,get -n 100000 -q -P 16
SET: 440528.62 requests per second, p50=1.343 msec
GET: 173310.22 requests per second, p50=4.047 msec
```

The jump in throughput shows the server handles back-to-back commands efficiently: 
the RESP parser reads one command at a time from a `bufio.Reader` without extra buffering, 
and responses are flushed once per command batch.

SET outperforms GET here because GET copies the stored value on every read 
(defensive copy, so callers cannot mutate internal state) and sends more bytes back. 
This is a deliberate correctness/performance trade-off; an `unsafe` variant 
could remove the copy but is not implemented.

## Testing

```bash
# All tests, with race detector
go test -race ./...

# Command-level benchmarks
go test -run '^$' -bench='BenchmarkDispatch' -benchmem ./internal/command

# Storage benchmarks
go test -run '^$' -bench=. -benchmem ./internal/storage/mapengine

# Benchmarks (protocol parsing)
go test -bench=. -benchmem -run=^$ ./internal/protocol/resp2

# Fuzz the RESP parser
go test -fuzz=FuzzReadValue -fuzztime=30s ./internal/protocol/resp2

# Fuzz the Redis-style key matcher
go test -fuzz=FuzzMatch -fuzztime=30s ./internal/glob
```

The RESP parser and key matcher are fuzzed for malformed input. The storage
engine is verified against a common contract (`storagetest.RunContractTests`),
so future implementations can be checked for compatibility. Implementations
with an injectable clock use `storagetest.RunContractTestsWithClock` to run TTL
contract cases deterministically without real sleeps.

## License
BSD 3-Clause. See [LICENSE](LICENSE).
