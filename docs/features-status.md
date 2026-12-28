# Feature Status Audit: `memory_cache_go`

Sources: `README.md`, `ARCHITECTURE.md`, `internal/`, `cmd/`, tests, and
`docs/plans/`. Checks at audit time: `go test -race ./...` and `go vet ./...`
pass.

## 1. Implemented

| Feature | Layer | Files | Tests | Redis-compat |
| --- | --- | --- | --- | --- |
| `GET` | command, storage | `internal/command/registry.go`, `internal/command/handlers.go`, `internal/storage/engine.go`, `internal/storage/mapengine/map_engine.go` | `internal/command/registry_test.go` (`TestSetThenGet`, `TestGetMissingReturnsNilBulk`, `TestGetWrongArgs`, `TestSetEmptyValue`), `internal/server/server_test.go` (`TestSetGetRoundTrip`, `TestGetMissing`), `internal/storage/storagetest/contract.go` (`GetMissing`, `GetCopiesOutput`, `BinaryKey`), `internal/storage/mapengine/map_engine_fuzz_test.go` (`FuzzGetCopiesOutput`) | Yes within RESP2: values, nil bulk for missing keys, empty values, binary data, and arity errors match Redis |
| `SET key value` | command, storage | `internal/command/registry.go`, `internal/command/handlers.go`, `internal/storage/mapengine/map_engine.go` | `internal/command/registry_test.go` (`TestSetThenGet`, `TestSetWrongArgs`, `TestSetEmptyValue`), `internal/server/server_test.go` (`TestSetGetRoundTrip`), `internal/storage/storagetest/contract.go` (`SetOverwrite`, `SetEmptyValue`, `SetClearsTTL`, `SetCopiesInput`, `SetCopiesKey`) | Yes for the basic `SET key value` form, including TTL clearing; `EX/PX/NX/XX` options are not implemented and are covered by a separate feature |
| `DEL` | command, storage | `internal/command/handlers.go`, `internal/storage/mapengine/map_engine.go` | `internal/command/registry_test.go` (`TestDel`, `TestDelMultipleKeys`, `TestDelDuplicateKeysCountedOnce`, `TestDelWrongArgs`), `internal/server/server_test.go` (`TestDel`, `TestDelMultipleOverWire`), `internal/storage/storagetest/contract.go` (`Del`, `DelMissing`, `DelMultiple`, `DelDuplicateKeys`, `DelNoKeys`) | Partial: normal, missing, and duplicate keys match; a physically present but expired key is deleted with response `1`, whereas Redis returns `0` |
| `EXISTS` | command, storage | `internal/command/handlers.go`, `internal/storage/mapengine/map_engine.go` | `internal/command/exists_persist_test.go` (`TestExistsResponse`, `TestExistsWrongArgs`), `internal/server/server_test.go` (`TestExistsAndPersistOverWire`), `internal/storage/storagetest/contract.go` (`ExistsMissing`, `ExistsCountsLiveKeys`, `ExistsExcludesExpired`) | Yes: repeated live keys are counted per occurrence; expired keys are excluded and lazily deleted |
| `EXPIRE` | command, storage, intparse | `internal/command/handlers.go`, `internal/storage/mapengine/map_engine.go`, `internal/intparse/intparse.go` | `internal/command/registry_test.go` (`TestExpire`, `TestExpireNonPositiveDeletes`, `TestExpireInvalidInteger`, `TestExpireIntegerSyntaxAndRange`, `TestExpireOverflow`), `internal/server/server_test.go` (`TestTTLOverWire`), `internal/storage/storagetest/contract.go` (`ExpireThenGetAfterDeadline`, `ExpireMissing`, `ExpireNonPositiveDeletes`, `ExpireResetsTTL`) | Partial: documented deviations — `+10` is accepted, the range is limited to `int32`, and `EXPIRE` on a physically expired key returns `1` instead of `0` |
| `PERSIST` | command, storage | `internal/command/handlers.go`, `internal/storage/mapengine/map_engine.go` | `internal/command/exists_persist_test.go` (`TestPersistResponse`, `TestPersistWrongArgs`), `internal/server/server_test.go` (`TestExistsAndPersistOverWire`), `internal/storage/storagetest/contract.go` (`PersistMissing`, `PersistPersistent`, `PersistRemovesTTL`, `PersistExpired`) | Yes: missing, persistent, and expired keys return `0`; removing a TTL returns `1` |
| `TTL` | command, storage | `internal/command/handlers.go`, `internal/storage/mapengine/map_engine.go` | `internal/command/ttl_test.go` (`TestTTLResponse`, `TestTTLWrongArgs`), `internal/server/server_test.go` (`TestTTLOverWire`), `internal/storage/storagetest/contract.go` (`TTLMissing`, `TTLPersistent`, `TTLExpiring`, `TTLExpiredRemovesKey`) | Yes: `-2` for missing/expired, `-1` for persistent, seconds truncated down; `PTTL` is absent |
| `KEYS` + glob patterns | command, storage, glob | `internal/glob/glob.go`, `internal/command/handlers.go`, `internal/storage/mapengine/map_engine.go` | `internal/glob/glob_test.go` (`TestMatch`, `TestMatchLongInputs`, `TestMatchNoAlloc`, `FuzzMatch`, `BenchmarkMatch`), `internal/command/keys_test.go` (`TestKeysResponse`, `TestKeysEmptyResponse`, `TestKeysWrongArgs`), `internal/server/server_test.go` (`TestKeysOverWire`), `internal/storage/storagetest/contract.go` (`KeysEmpty`, `KeysPatterns`, `KeysExcludeExpired`, `KeysCopyOutput`) | Yes: `*`, `?`, character classes, ranges, `^` negation, escaping, and binary bytes match Redis probes; expired keys are excluded |
| Storage Engine + `MapEngine` | storage | `internal/storage/engine.go`, `internal/storage/mapengine/map_engine.go` | `internal/storage/mapengine/contract_test.go` (`TestMapEngineContract`), `internal/storage/mapengine/map_engine_test.go` (`TestConcurrentAccess`, `TestConcurrentSameKey`), `internal/storage/mapengine/map_engine_fuzz_test.go` (`FuzzSetGetInvariant`, `FuzzSetCopiesInput`, `FuzzOperationsSequence`), `internal/storage/mapengine/map_engine_bench_test.go` | Internal layer; command-visible deviations are inherited from lazy expiration (`DEL`, `EXPIRE`, `Len`) |
| Shared storage contract suite | storage test infrastructure | `internal/storage/storagetest/contract.go` | `internal/storage/mapengine/contract_test.go` (`TestMapEngineContract` runs all contract subtests) | Internal test contract; does not affect wire behavior |
| RESP2 protocol reader/writer | protocol | `internal/protocol/resp2/reader.go`, `internal/protocol/resp2/value.go`, `internal/protocol/resp2/writer.go` | `internal/protocol/resp2/reader_test.go`, `internal/protocol/resp2/writer_test.go` (`TestWrite*`, `TestRoundTrip`, `TestWriteToNoAllocs`), `internal/protocol/resp2/reader_fuzz_test.go` (`FuzzReadValue`), `internal/protocol/resp2/bench_test.go` | Partial: basic RESP2 types and `redis-cli` work; inline commands are unsupported; there is no array nesting-depth limit or line-length limit; a leading `+` in integers is accepted |
| `intparse` | intparse | `internal/intparse/intparse.go` | `internal/intparse/intparse_test.go` (`TestParseInt64`, `TestParseInt32`, `TestParseIntNoAlloc`, `TestParseInt32NoAlloc`, `FuzzParseInt64`, `BenchmarkParseInt64`) | Internal package; observable deviations through `EXPIRE` — `+10` is accepted and the range is limited to `int32` |
| Command registry and case-insensitive dispatch | command | `internal/command/registry.go` | `internal/command/registry_test.go` (`TestUnknownCommand`, `TestCommandCaseInsensitive`, arity tests), `internal/command/bench_test.go` (`BenchmarkDispatch*`) | Partial: command names are case-insensitive; unknown-command error is `ERR unknown command 'FOO'` without Redis's `, with args beginning with: ` suffix |
| TCP server, dispatch, and basic shutdown | server | `internal/server/server.go` | `internal/server/server_test.go` (`TestSetGetRoundTrip`, `TestGetMissing`, `TestDel*OverWire`, `TestTTLOverWire`, `TestKeysOverWire`, `TestExistsAndPersistOverWire`, `TestPipelinedCommands`, `TestUnknownCommandOverWire`, `TestWrongArgCountOverWire`, `TestProtocolErrorClosesConnection`, `TestConcurrentClients`, `TestGracefulShutdown`, `TestListenAndServeReturnsNilOnShutdown`) | Partial: commands and errors are handled as in a RESP2 server; a protocol error closes only that connection; there are no timeouts, connection limits, inline commands, or in-flight command draining on shutdown |
| Binary `cmd/memory-cache` | cmd | `cmd/memory-cache/main.go` | No automated tests (`cmd/memory-cache [no test files]`); verified manually via README quick start, flags, and signal shutdown | Yes for use through `redis-cli`; only `-addr` and `-log-level` are supported; there are no Redis CLI flags and no `CONFIG` command (expected `redis-benchmark` warning) |

## 2. Not Implemented

Priorities: **High** — fixes current limitations/risks or unblocks a critical
next step; **Medium** — important feature expansion; **Low** — optimization,
observability, or a layer that depends on other not-yet-implemented parts.

| Feature | Layer | Planned in | Priority | Notes |
| --- | --- | --- | --- | --- |
| `pttl-expireat-commands` | command, storage | `docs/plans/pttl-expireat-commands.md` | Medium | Only `TTL`/`EXPIRE` exist; `PTTL`, `EXPIREAT`, and `PEXPIREAT` are absent |
| `active-ttl-reaper` | storage, server lifecycle | `docs/plans/active-ttl-reaper.md` | Medium | No background cleanup; expired keys remain in the map until accessed. Depends on expiration index/clock |
| `expiration-index` | storage | `docs/plans/expiration-index.md` | Medium | No deadline index for efficiently finding expired keys; required by the reaper |
| `injectable-clock` | storage | `docs/plans/injectable-clock.md` | High | `mapengine` uses `time.Now()` directly; without an injectable clock, TTL, reaper, persistence, and metrics cannot be tested deterministically |
| `basic-commands` | command, storage | `docs/plans/basic-commands.md` | High | `PING`, `TYPE`, `STRLEN`, and `APPEND` are absent; `PING` is needed for clients and health checks |
| `mget-mset-commands` | command, storage | `docs/plans/mget-mset-commands.md` | Medium | No `MGET`/`MSET` or atomic batch writes |
| `counter-commands` | command, storage | `docs/plans/counter-commands.md` | Medium | No `INCR`, `DECR`, `INCRBY`, or atomic integer logic |
| `set-options` | command, storage | `docs/plans/set-options.md` | High | `SET` accepts only `key value`; `EX`, `PX`, `NX`, and `XX` are absent and rejected as wrong number of arguments |
| `getdel-getex-commands` | command, storage | `docs/plans/getdel-getex-commands.md` | Medium | No `GETDEL` or `GETEX` with `EX`/`PX`/`EXAT`/`PXAT`/`PERSIST` |
| `command-metadata` | command | `docs/plans/command-metadata.md` | Medium | The registry is only `map[string]Handler`; there is no arity, read/write flags, or allowed-option metadata, and validation is spread across handlers |
| `server-timeouts` | server, cmd | `docs/plans/server-timeouts.md` | High | No `SetReadDeadline`/`SetWriteDeadline` or idle timeout; a slow or stalled client occupies a goroutine indefinitely |
| `connection-limits` | server, cmd | `docs/plans/connection-limits.md` | High | No connection limit or slow-client protection; only OS-level limits apply |
| `buffered-writer` | server, resp2 | `docs/plans/buffered-writer.md` | Medium | `resp2.Writer` writes directly to `net.Conn`; there is no `bufio.Writer`, explicit `Flush`, or pipelining flush strategy |
| `cpu-allocation-profiling` | cmd, server | `docs/plans/cpu-allocation-profiling.md` | Low | No pprof hooks, flags, or documented profiling workflow; only Go benchmarks exist |
| `reduce-intermediate-conversions` | resp2, command, storage | `docs/plans/reduce-intermediate-conversions.md` | Low | `strings.ToUpper` in dispatch, `fmt.Fprintf` in the writer, and intermediate conversions remain; `intparse` is already allocation-free |
| `resp-dispatch-optimization` | resp2, command, server | `docs/plans/resp-dispatch-optimization.md` | Low | No optimization of value representation or dispatch lookup; current types and map registry are the baseline implementation |
| `reduce-response-writes` | resp2, server | `docs/plans/reduce-response-writes.md` | Low | `BulkStringValue.WriteTo` performs up to three `Write` calls; primitives use `fmt.Fprintf`; no coalescing or counting-writer tests |
| `sharded-storage` | storage, mapengine | `docs/plans/sharded-storage.md` | Medium | A single map and one `sync.RWMutex`; all writes are serialized; no sharding |
| `memory-accounting` | storage | `docs/plans/memory-accounting.md` | Medium | No per-key/value memory accounting or `MaxMemory`; no OOM semantics |
| `eviction-policy` | storage, cmd | `docs/plans/eviction-policy.md` | Medium | No LRU metadata or eviction; depends on `memory-accounting` |
| `snapshot-persistence` | persistence, storage, cmd | `docs/plans/snapshot-persistence.md` | Medium | No format, export/import, or snapshot file writer |
| `operation-log-aof` | persistence, storage, command | `docs/plans/operation-log-aof.md` | Medium | No mutation log, framing/checksum, or replay |
| `startup-recovery` | cmd, persistence | `docs/plans/startup-recovery.md` | Medium | The binary always starts with an empty `MapEngine`; no snapshot/AOF loading |
| `fsync-strategies` | persistence, cmd | `docs/plans/fsync-strategies.md` | Low | No `always`/`everysec`/`no` policies; depends on persistence writers |
| `atomic-snapshot-replacement` | persistence | `docs/plans/atomic-snapshot-replacement.md` | Medium | No temp file + sync + atomic rename + cleanup helper; depends on snapshot |
| `connection-command-metrics` | metrics, server | `docs/plans/connection-command-metrics.md` | Medium | No metrics package, connection/command counters, or snapshot API |
| `hit-miss-metrics` | metrics, command | `docs/plans/hit-miss-metrics.md` | Low | No hit/miss counters or binding to read commands |
| `expiration-eviction-metrics` | metrics, storage | `docs/plans/expiration-eviction-metrics.md` | Low | No expired/evicted counters; depends on reaper and eviction |
| `cache-size-metrics` | metrics, storage | `docs/plans/cache-size-metrics.md` | Low | No cache-size gauge; depends on live `Len` and `memory-accounting` |
| `latency-histogram` | metrics, server | `docs/plans/latency-histogram.md` | Low | No histogram or command execution timing instrumentation |
| `metrics-exposure` | command, metrics | `docs/plans/metrics-exposure.md` | Medium | No `INFO` command or other metrics endpoint; requires a metrics collector |

## 3. README vs Code Discrepancies

| README | Code | Files |
| --- | --- | --- |
| The Pipelining section says "responses are flushed once per command batch" | There is no buffered writer or `Flush`: `resp2.Writer` writes directly to `net.Conn` for every response; `BulkStringValue.WriteTo` performs up to three sequential `Write` calls | `README.md` (Pipelining), `internal/protocol/resp2/writer.go`, `internal/protocol/resp2/value.go`, `internal/server/server.go` |
| The Features section describes TTL as "lazy cleanup" without caveats | Lazy cleanup exists in `Get`, `Expire`, `Exists`, `Persist`, `Ttl`, and `Keys`, but `Del` deletes a physically present expired key and counts it as removed, while `Len` returns the physical entry count including expired entries | `README.md` (Features), `internal/storage/mapengine/map_engine.go` (`Del`, `Len`, `Expire`), `docs/plans/consistent-expiration-semantics.md` |
| The command table describes `EXPIRE key seconds` only as "`1` if TTL was set, `0` if the key is missing" | `EXPIRE` with `seconds <= 0` returns `1` for an existing key and makes it expired; `+10` is also accepted and the range is limited to `int32`, none of which is documented in README | `README.md` (Commands), `internal/command/handlers.go` (`handleExpire`), `internal/storage/mapengine/map_engine.go` (`Expire`), `internal/intparse/intparse.go` |
| The Quick Start shows `TTL foo` → `(integer) 10` after `EXPIRE foo 10` | `TTL` returns `remaining / time.Second`, truncating the remainder; after the network round trip the remainder is already below 10 seconds, so the result is `9` (the test allows `9` or `10`) | `README.md` (Quick Start), `internal/command/handlers.go` (`handleTTL`), `internal/server/server_test.go` (`TestTTLOverWire`) |

Other README claims — the implemented command list, `-addr` and `-log-level`
flags, binary-safe keys/values, `KEYS` pattern syntax, package structure, and
test/benchmark commands — match the code.

## 4. Partially Implemented

| Feature | What works | What's missing |
| --- | --- | --- |
| Consistent expired-key semantics (`consistent-expiration-semantics`) | `Get`, `Exists`, `Persist`, `Ttl`, and `Keys` exclude or lazily delete expired keys; `Set` clears TTL; contract tests cover expired scenarios for `Exists`, `Keys`, `Ttl`, `Persist`, and `Get` | `Del` counts a physically expired key as deleted (`1` instead of Redis `0`); `Len` includes expired entries; `Expire` on an expired key returns `1` instead of `0`; there are no deterministic fake-clock tests or a full matrix for all methods |
| RESP2 limits (`resp-limits`) | Hard-coded `maxBulkLen = 512 MiB` and `maxArrayLen = 1_048_576` exist; negative lengths other than `-1` are validated; `TestReadBulkDoesNotAllocateBeforeValidation` checks no allocation happens before validation | No configurable `Limits`/options, no array nesting-depth limit, no line/simple/error string length limit, no configuration plumbing from server/cmd, and no TCP tests for over-limit frames verifying connection isolation |
| Graceful shutdown with in-flight drain (`graceful-shutdown-drain`) | `Shutdown` closes the listener, cancels the context, has a watchdog close connections, and waits for handlers with a bound from the passed context; shutdown is idempotent and shutdown-before-serve is handled; `main` handles SIGINT/SIGTERM with a 5-second timeout | No draining: active connections are closed immediately through context cancellation/watchdog rather than waiting for the current command to finish and flush its reply; no idle/in-flight distinction, slow-handler drain/timeout tests, or drain timeout logging |
| Benchmark matrix (`benchmark-matrix`) | README records `redis-benchmark` `SET`/`GET` results for `-P 1` and `-P 16` and the expected `CONFIG` warning; the repository has Go benchmarks for command, storage, and resp2 | No matrix runner script/tool, key/value size dimension, automatic process/key lifecycle and cleanup, or reproducible methodology report |
| Storage concurrency benchmarks (`storage-concurrency-benchmarks`) | Parallel benchmarks `BenchmarkSetParallelDifferentKeys`, `BenchmarkSetParallelSameKey`, `BenchmarkGetParallel`, `BenchmarkMixedParallel` and concurrency tests `TestConcurrentAccess`, `TestConcurrentSameKey` exist (pass under `-race`) | No matrix with `-cpu=1,2,4,8`, small-hot-set/many-key distributions, TTL/large-value workloads, final-state assertions, multi-key deadlock tests, shard-count comparisons, or benchstat documentation |

## Recommendation: Next 3 Features to Implement

1. **`injectable-clock`** — a small foundational feature: it removes direct
   `time.Now()` calls from `MapEngine` and enables deterministic TTL tests; it
   is required for the correct implementation of later expiration/persistence/
   metrics features.
2. **`consistent-expiration-semantics`** — fixes existing Redis deviations in
   `DEL`, `EXPIRE`, and `Len` and completes the partially implemented TTL
   contract; implement immediately after `injectable-clock` (or in the same
   increment).
3. **`basic-commands`** — adds `PING`, `TYPE`, `STRLEN`, and `APPEND`; `PING`
   is critical for health checks and Redis client compatibility, while the
   other commands provide visible user functionality at low complexity.

The next candidates after this package are `set-options`, `server-timeouts`,
and `connection-limits`.
