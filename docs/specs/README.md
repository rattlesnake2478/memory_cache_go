# Plan.md Features: Specs and Implementation Plans

This index covers features derived from `Plan.md`. Each feature has a spec in
`docs/specs/` and an implementation plan in `docs/plans/`. All listed features
are planned and not yet implemented in the current codebase.

| Feature | Spec | Plan | Status |
| --- | --- | --- | --- |
| PTTL, EXPIREAT, PEXPIREAT commands | [pttl-expireat-commands.md](pttl-expireat-commands.md) | [../plans/pttl-expireat-commands.md](../plans/pttl-expireat-commands.md) | PLANNED |
| Active TTL reaper | [active-ttl-reaper.md](active-ttl-reaper.md) | [../plans/active-ttl-reaper.md](../plans/active-ttl-reaper.md) | PLANNED |
| Expiration index | [expiration-index.md](expiration-index.md) | [../plans/expiration-index.md](../plans/expiration-index.md) | PLANNED |
| Consistent expired-key semantics | [consistent-expiration-semantics.md](consistent-expiration-semantics.md) | [../plans/consistent-expiration-semantics.md](../plans/consistent-expiration-semantics.md) | PLANNED |
| Injectable clock | [injectable-clock.md](injectable-clock.md) | [../plans/injectable-clock.md](../plans/injectable-clock.md) | PLANNED |
| Basic commands (PING, TYPE, STRLEN, APPEND) | [basic-commands.md](basic-commands.md) | [../plans/basic-commands.md](../plans/basic-commands.md) | PLANNED |
| MGET and MSET commands | [mget-mset-commands.md](mget-mset-commands.md) | [../plans/mget-mset-commands.md](../plans/mget-mset-commands.md) | PLANNED |
| Counter commands (INCR, DECR, INCRBY) | [counter-commands.md](counter-commands.md) | [../plans/counter-commands.md](../plans/counter-commands.md) | PLANNED |
| SET options (EX, PX, NX, XX) | [set-options.md](set-options.md) | [../plans/set-options.md](../plans/set-options.md) | PLANNED |
| GETDEL and GETEX commands | [getdel-getex-commands.md](getdel-getex-commands.md) | [../plans/getdel-getex-commands.md](../plans/getdel-getex-commands.md) | PLANNED |
| Command metadata | [command-metadata.md](command-metadata.md) | [../plans/command-metadata.md](../plans/command-metadata.md) | PLANNED |
| RESP2 size and depth limits | [resp-limits.md](resp-limits.md) | [../plans/resp-limits.md](../plans/resp-limits.md) | PLANNED |
| Idle timeout and read/write deadlines | [server-timeouts.md](server-timeouts.md) | [../plans/server-timeouts.md](../plans/server-timeouts.md) | PLANNED |
| Connection limits and slow-client protection | [connection-limits.md](connection-limits.md) | [../plans/connection-limits.md](../plans/connection-limits.md) | PLANNED |
| Buffered writer and flush strategy | [buffered-writer.md](buffered-writer.md) | [../plans/buffered-writer.md](../plans/buffered-writer.md) | PLANNED |
| Graceful shutdown with in-flight drain | [graceful-shutdown-drain.md](graceful-shutdown-drain.md) | [../plans/graceful-shutdown-drain.md](../plans/graceful-shutdown-drain.md) | PLANNED |
| CPU and allocation profiling | [cpu-allocation-profiling.md](cpu-allocation-profiling.md) | [../plans/cpu-allocation-profiling.md](../plans/cpu-allocation-profiling.md) | PLANNED |
| Remove intermediate conversions | [reduce-intermediate-conversions.md](reduce-intermediate-conversions.md) | [../plans/reduce-intermediate-conversions.md](../plans/reduce-intermediate-conversions.md) | PLANNED |
| RESP value and dispatch optimization | [resp-dispatch-optimization.md](resp-dispatch-optimization.md) | [../plans/resp-dispatch-optimization.md](../plans/resp-dispatch-optimization.md) | PLANNED |
| Reduce write calls per response | [reduce-response-writes.md](reduce-response-writes.md) | [../plans/reduce-response-writes.md](../plans/reduce-response-writes.md) | PLANNED |
| Benchmark matrix (pipelines, key/value sizes) | [benchmark-matrix.md](benchmark-matrix.md) | [../plans/benchmark-matrix.md](../plans/benchmark-matrix.md) | PLANNED |
| Sharded storage | [sharded-storage.md](sharded-storage.md) | [../plans/sharded-storage.md](../plans/sharded-storage.md) | PLANNED |
| Memory accounting and max memory | [memory-accounting.md](memory-accounting.md) | [../plans/memory-accounting.md](../plans/memory-accounting.md) | PLANNED |
| Eviction policy (LRU) | [eviction-policy.md](eviction-policy.md) | [../plans/eviction-policy.md](../plans/eviction-policy.md) | PLANNED |
| Storage concurrency benchmarks and hot-key contention | [storage-concurrency-benchmarks.md](storage-concurrency-benchmarks.md) | [../plans/storage-concurrency-benchmarks.md](../plans/storage-concurrency-benchmarks.md) | PLANNED |
| Snapshot persistence | [snapshot-persistence.md](snapshot-persistence.md) | [../plans/snapshot-persistence.md](../plans/snapshot-persistence.md) | PLANNED |
| Operation log (AOF) | [operation-log-aof.md](operation-log-aof.md) | [../plans/operation-log-aof.md](../plans/operation-log-aof.md) | PLANNED |
| Startup recovery | [startup-recovery.md](startup-recovery.md) | [../plans/startup-recovery.md](../plans/startup-recovery.md) | PLANNED |
| fsync strategies | [fsync-strategies.md](fsync-strategies.md) | [../plans/fsync-strategies.md](../plans/fsync-strategies.md) | PLANNED |
| Atomic snapshot replacement | [atomic-snapshot-replacement.md](atomic-snapshot-replacement.md) | [../plans/atomic-snapshot-replacement.md](../plans/atomic-snapshot-replacement.md) | PLANNED |
| Connection and processed command metrics | [connection-command-metrics.md](connection-command-metrics.md) | [../plans/connection-command-metrics.md](../plans/connection-command-metrics.md) | PLANNED |
| Hit/miss metrics | [hit-miss-metrics.md](hit-miss-metrics.md) | [../plans/hit-miss-metrics.md](../plans/hit-miss-metrics.md) | PLANNED |
| Expiration and eviction metrics | [expiration-eviction-metrics.md](expiration-eviction-metrics.md) | [../plans/expiration-eviction-metrics.md](../plans/expiration-eviction-metrics.md) | PLANNED |
| Cache size metrics | [cache-size-metrics.md](cache-size-metrics.md) | [../plans/cache-size-metrics.md](../plans/cache-size-metrics.md) | PLANNED |
| Command latency histogram | [latency-histogram.md](latency-histogram.md) | [../plans/latency-histogram.md](../plans/latency-histogram.md) | PLANNED |
| Metrics exposure via INFO | [metrics-exposure.md](metrics-exposure.md) | [../plans/metrics-exposure.md](../plans/metrics-exposure.md) | PLANNED |

## Notes

- Shared Redis (`redis-cli -h redis`) was probed only with namespaced
  `__plan_spec__:*` keys, which were removed after checks; shared Redis
  configuration was not modified.
- Each spec records current-code baseline, intended behavior, non-goals, and
  Redis-compatibility notes for its Plan.md item.
- Existing retrospective specs and plans for already implemented baseline
  features remain in `docs/specs/` and `docs/plans/` and are not part of this
  Plan.md feature index.
