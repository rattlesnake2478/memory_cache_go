# memory_cache_go

An in-memory key-value store written in Go, inspired by Redis. 

This is a learning project. The goal is to practice systems programming: 
concurrency, network protocols, layered architecture, and benchmarking. 
It is not production-ready and does not aim to be.

## Features

Currently implemented:
- **Commands:** `GET`, `SET`, `DEL`, `EXPIRE` (RESP2 protocol)
- **Storage:** thread-safe map with `sync.RWMutex`
- **TTL:** lazy expiration on read
- **Protocol:** hand-written RESP2 parser and serializer (zero allocations on hot path)
- **Compatibility:** works with standard `redis-cli`

Not implemented (yet):
- Active TTL reaper (expired keys are cleaned lazily)
- `TTL`, `PERSIST`, `PING`, `EXISTS`, `KEYS` commands
- Sharding (single map for now)
- RESP3, transactions, pub/sub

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
127.0.0.1:6379> EXPIRE foo 10
(integer) 1
127.0.0.1:6379> DEL foo
(integer) 1
```

## Flags

- addr — TCP address to listen on (default 127.0.0.1:6379)

- log-level — debug, info, warn, error (default info)

## Architecture
The project is split into layers. Each layer knows only about the one below it:

```
cmd/memory-cache/          — binary: flags, wiring, graceful shutdown
internal/server/           — TCP listener, connection lifecycle, dispatch
internal/command/          — command registry and handlers
internal/protocol/resp2    — RESP2 reader/writer (no knowledge of commands)
internal/storage/          — Engine interface and contract tests
internal/storage/mapengine — mapengine implementation (map + sync.RWMutex)
```

Why this split:

 - protocol doesn't know what a "command" is — it just parses bytes into values.

 - command doesn't know about TCP — it takes parsed arguments and returns a value.

 - storage doesn't know about RESP — it stores []byte values.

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

# Benchmarks (protocol parsing)
go test -bench=. -benchmem -run=^$ ./internal/protocol/resp2

# Fuzz the RESP parser
go test -fuzz=FuzzReadValue -fuzztime=30s ./internal/protocol/resp2
```

The RESP2 parser is allocation-free on the hot path (ReadSimpleString, ReadInteger, ReadBulkString), verified by benchmarks. The storage engine is verified against a common contract (storagetest.RunContractTests) so any future implementation can be checked for compatibility.

## License
BSD 3-Clause. See [LICENSE](LICENSE).