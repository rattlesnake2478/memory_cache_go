# memory_cache_go

An in-memory key-value store written in Go, inspired by Redis.
This is a learning project — the goal is to practice concurrency,
network protocol design, and benchmarking.

## Status

Early stage. Implemented so far:

- `MapEngine`: a thread-safe in-memory engine backed by `map` + `sync.RWMutex`
  - `Get`, `Set`, `Del`, `Expire`, `Len`
  - Lazy TTL expiration on read
  - Defensive copying on `Get`/`Set` (callers cannot mutate stored data)
- Unit tests, race tests, benchmarks, and fuzz targets

Not yet implemented: network server, RESP protocol, active TTL reaper,
sharded engine.

## Layout

```
internal/
storage/ # Engine interface
storage/mapengine/ # map-based implementation
```

## Usage

```go
import "github.com/rattlesnake2478/memory_cache_go/internal/storage/mapengine"

e := mapengine.New()
e.Set("key", []byte("value"))
v, ok := e.Get("key")
e.Expire("key", 5*time.Second)
e.Del("key")
```

> Note: internal/ means this package is not importable from outside
> the module. This will change once a stable public API is defined.

## Testing

```bash
# unit + race
go test -race ./...

# benchmarks
go test -bench=. -benchmem -run=^$ ./internal/storage/mapengine

# fuzzing (one target at a time)
go test -fuzz=FuzzSetGetInvariant -fuzztime=30s ./internal/storage/mapengine
```

## License
BSD 3-Clause. See [LICENSE](LICENSE).