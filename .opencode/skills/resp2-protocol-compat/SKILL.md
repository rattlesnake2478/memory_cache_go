---
name: RESP2 Protocol Compatibility
description: Verify command behavior matches Redis RESP2 semantics using redis-cli probes
---

Use the shared Redis at `redis` as reference:

1. Run the same command sequence against both your server and `redis-cli -h redis`.
2. Compare RESP2 wire format (bulk strings, integers, arrays, nil, errors).
3. Pay special attention to: TTL return values (-1, -2), EXISTS counting repeated args, SET clearing TTL.
4. Use namespaced probe keys like `__compat_test__:<feature>:<random>` and delete after.
