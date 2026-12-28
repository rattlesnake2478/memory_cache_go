// Package storagetest provides a shared contract test suite for storage.Engine
// implementations. It is a regular package (not _test.go) so that other
// packages can import it from their own tests.
package storagetest

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rattlesnake2478/memory_cache_go/internal/storage"
)

// ContractClock is a controllable clock used for deterministic TTL contract
// tests. storage.FakeClock satisfies it.
type ContractClock interface {
	storage.Clock
	Advance(d time.Duration)
}

var _ ContractClock = (*storage.FakeClock)(nil)

type contractEnv struct {
	engine storage.Engine
	clock  ContractClock
}

// advance moves time forward by d using the injected clock, or falls back to a
// real sleep for implementations constructed without a controllable clock.
func (env contractEnv) advance(d time.Duration) {
	if env.clock != nil {
		env.clock.Advance(d)
		return
	}
	time.Sleep(d)
}

// RunContractTests runs the full Engine contract against the implementation
// produced by newEngine. TTL cases use short real sleeps; implementations with
// injectable clocks should use RunContractTestsWithClock instead.
func RunContractTests(t *testing.T, newEngine func() storage.Engine) {
	t.Helper()
	runContractTests(t, func() contractEnv {
		return contractEnv{engine: newEngine()}
	})
}

// RunContractTestsWithClock runs the full Engine contract using a fresh fake
// clock per subtest and explicit time advancement instead of real sleeps.
func RunContractTestsWithClock(t *testing.T, newEngine func(storage.Clock) storage.Engine) {
	t.Helper()
	runContractTests(t, func() contractEnv {
		clock := storage.NewFakeClock(time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC))
		return contractEnv{engine: newEngine(clock), clock: clock}
	})
}

func runContractTests(t *testing.T, newEnv func() contractEnv) {
	t.Helper()

	run := func(name string, fn func(t *testing.T, e storage.Engine)) {
		t.Run(name, func(t *testing.T) {
			fn(t, newEnv().engine)
		})
	}
	runWithClock := func(name string, fn func(t *testing.T, env contractEnv)) {
		t.Run(name, func(t *testing.T) {
			fn(t, newEnv())
		})
	}

	run("GetMissing", testGetMissing)
	run("SetGet", testSetGet)
	run("SetOverwrite", testSetOverwrite)
	run("SetEmptyValue", testSetEmptyValue)
	run("KeysEmpty", testKeysEmpty)
	run("KeysPatterns", testKeysPatterns)
	runWithClock("KeysExcludeExpired", testKeysExcludeExpired)
	run("KeysCopyOutput", testKeysCopyOutput)
	run("BinaryKey", testBinaryKey)
	run("Del", testDel)
	run("DelMissing", testDelMissing)
	run("DelMultiple", testDelMultiple)
	run("DelDuplicateKeys", testDelDuplicateKeys)
	run("DelNoKeys", testDelNoKeys)
	runWithClock("ExpireThenGetAfterDeadline", testExpireThenGetAfterDeadline)
	run("ExpireMissing", testExpireMissing)
	run("ExpireNonPositiveDeletes", testExpireNonPositiveDeletes)
	runWithClock("ExpireResetsTTL", testExpireResetsTTL)
	runWithClock("ExpireBoundary", testExpireBoundary)
	run("ExistsMissing", testExistsMissing)
	run("ExistsCountsLiveKeys", testExistsCountsLiveKeys)
	runWithClock("ExistsExcludesExpired", testExistsExcludesExpired)
	run("PersistMissing", testPersistMissing)
	run("PersistPersistent", testPersistPersistent)
	run("PersistRemovesTTL", testPersistRemovesTTL)
	runWithClock("PersistExpired", testPersistExpired)
	run("TTLMissing", testTTLMissing)
	run("TTLPersistent", testTTLPersistent)
	run("TTLExpiring", testTTLExpiring)
	runWithClock("TTLExpiredRemovesKey", testTTLExpiredRemovesKey)
	run("SetClearsTTL", testSetClearsTTL)
	run("Len", testLen)
	run("SetCopiesInput", testSetCopiesInput)
	run("SetCopiesKey", testSetCopiesKey)
	run("GetCopiesOutput", testGetCopiesOutput)
}

// --- individual contract cases ---

func testGetMissing(t *testing.T, e storage.Engine) {
	t.Helper()

	_, ok := e.Get([]byte("nope"))
	assert.False(t, ok, "Get on missing key must return ok=false")
}

func testSetGet(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))
	got, ok := e.Get(key)
	require.True(t, ok, "Get after Set must return ok=true")
	assert.Equal(t, []byte("v"), got)
}

func testSetOverwrite(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v1"))
	e.Set(key, []byte("v2"))

	got, ok := e.Get(key)
	require.True(t, ok)
	assert.Equal(t, []byte("v2"), got, "second Set must overwrite the first")
}

func testSetEmptyValue(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte{})
	got, ok := e.Get(key)
	require.True(t, ok, "empty value must still count as present")
	assert.Empty(t, got, "empty value must round-trip as empty")
}

func testKeysEmpty(t *testing.T, e storage.Engine) {
	t.Helper()

	keys := e.Keys([]byte("*"))
	assert.Empty(t, keys)
}

func testKeysPatterns(t *testing.T, e storage.Engine) {
	t.Helper()

	allKeys := [][]byte{
		[]byte("alpha"),
		[]byte("beta"),
		[]byte("a1"),
		[]byte("x"),
		[]byte("slash/child"),
		[]byte("literal*"),
		[]byte("namespace:key"),
		{0x00, 0xFF, 'k'},
	}
	for _, key := range allKeys {
		e.Set(key, []byte("v"))
	}

	tests := []struct {
		name    string
		pattern []byte
		want    [][]byte
	}{
		{
			name:    "all keys",
			pattern: []byte("*"),
			want:    allKeys,
		},
		{
			name:    "prefix",
			pattern: []byte("a*"),
			want: [][]byte{
				[]byte("alpha"),
				[]byte("a1"),
			},
		},
		{
			name:    "single byte",
			pattern: []byte("?"),
			want:    [][]byte{[]byte("x")},
		},
		{
			name:    "character class",
			pattern: []byte("[ab]*"),
			want: [][]byte{
				[]byte("alpha"),
				[]byte("beta"),
				[]byte("a1"),
			},
		},
		{
			name:    "negated character class",
			pattern: []byte("[^a]*"),
			want: [][]byte{
				[]byte("beta"),
				[]byte("x"),
				[]byte("slash/child"),
				[]byte("literal*"),
				[]byte("namespace:key"),
				{0x00, 0xFF, 'k'},
			},
		},
		{
			name:    "literal wildcard",
			pattern: []byte(`literal\*`),
			want:    [][]byte{[]byte("literal*")},
		},
		{
			name:    "namespace delimiter",
			pattern: []byte("namespace:*"),
			want:    [][]byte{[]byte("namespace:key")},
		},
		{
			name:    "binary pattern",
			pattern: []byte{0x00, 0xFF, '?'},
			want:    [][]byte{{0x00, 0xFF, 'k'}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ElementsMatch(t, tt.want, e.Keys(tt.pattern))
		})
	}
}

func testKeysExcludeExpired(t *testing.T, env contractEnv) {
	t.Helper()

	e := env.engine
	live := []byte("live")
	expired := []byte("expired")
	e.Set(live, []byte("v"))
	e.Set(expired, []byte("v"))
	require.True(t, e.Expire(expired, 10*time.Millisecond))
	env.advance(20 * time.Millisecond)

	assert.ElementsMatch(t, [][]byte{live}, e.Keys([]byte("*")))
}

func testKeysCopyOutput(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("alpha")
	e.Set(key, []byte("v"))

	first := e.Keys([]byte("*"))
	require.Len(t, first, 1)
	first[0][0] = 'X'

	assert.ElementsMatch(t, [][]byte{key}, e.Keys([]byte("*")))
}

func testBinaryKey(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte{0x00, 0xFF, 0x7F, 'k'}
	e.Set(key, []byte("v"))

	got, ok := e.Get(key)
	require.True(t, ok, "binary key must round-trip")
	assert.Equal(t, []byte("v"), got)
}

func testDel(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))
	assert.Equal(t, 1, e.Del(key), "Del on existing key must return 1")
	assert.Zero(t, e.Del(key), "Del on already-deleted key must return 0")

	_, ok := e.Get(key)
	assert.False(t, ok, "Get after Del must return ok=false")
}

func testDelMissing(t *testing.T, e storage.Engine) {
	t.Helper()

	assert.Zero(t, e.Del([]byte("nope")), "Del on missing key must return 0")
}

func testDelMultiple(t *testing.T, e storage.Engine) {
	t.Helper()

	a := []byte("a")
	b := []byte("b")
	keep := []byte("keep")
	e.Set(a, []byte("1"))
	e.Set(b, []byte("2"))
	e.Set(keep, []byte("3"))

	deleted := e.Del(a, b, []byte("missing"))
	assert.Equal(t, 2, deleted, "Del must count only existing keys")

	_, ok := e.Get(a)
	assert.False(t, ok, "first requested key must be deleted")
	_, ok = e.Get(b)
	assert.False(t, ok, "second requested key must be deleted")
	_, ok = e.Get(keep)
	assert.True(t, ok, "keys not passed to Del must remain")
}

func testDelDuplicateKeys(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))

	deleted := e.Del(key, key)
	assert.Equal(t, 1, deleted, "a duplicate key must be counted only once")

	_, ok := e.Get(key)
	assert.False(t, ok, "duplicate-key Del must remove the key")
}

func testDelNoKeys(t *testing.T, e storage.Engine) {
	t.Helper()

	deleted := e.Del()
	assert.Zero(t, deleted, "Del without keys must delete and count nothing")
}

func testExpireThenGetAfterDeadline(t *testing.T, env contractEnv) {
	t.Helper()

	e := env.engine
	key := []byte("k")
	e.Set(key, []byte("v"))
	require.True(t, e.Expire(key, 20*time.Millisecond))

	_, ok := e.Get(key)
	require.True(t, ok, "key must still be present before TTL deadline")

	env.advance(40 * time.Millisecond)

	_, ok = e.Get(key)
	assert.False(t, ok, "key must be gone after TTL deadline")
}

func testExpireMissing(t *testing.T, e storage.Engine) {
	t.Helper()

	assert.False(t, e.Expire([]byte("nope"), time.Second), "Expire on missing key must return false")
}

func testExpireNonPositiveDeletes(t *testing.T, e storage.Engine) {
	t.Helper()

	assert.False(t, e.Expire([]byte("nope"), 0), "Expire(0) on missing key must return false")
	assert.False(t, e.Expire([]byte("nope"), -time.Second), "Expire(negative) on missing key must return false")

	key := []byte("k")
	e.Set(key, []byte("v"))
	require.True(t, e.Expire(key, 0))
	_, ok := e.Get(key)
	assert.False(t, ok, "Expire(0) must delete the key")
	assert.Zero(t, e.Len(), "Expire(0) must eagerly delete the key")
	assert.Zero(t, e.Del(key), "key removed by Expire(0) must not be countable by Del")

	key2 := []byte("k2")
	e.Set(key2, []byte("v"))
	require.True(t, e.Expire(key2, -time.Second))
	_, ok = e.Get(key2)
	assert.False(t, ok, "Expire(negative) must delete the key")
	assert.Zero(t, e.Len(), "Expire(negative) must eagerly delete the key")
	assert.Zero(t, e.Del(key2), "key removed by Expire(negative) must not be countable by Del")
}

func testExpireResetsTTL(t *testing.T, env contractEnv) {
	t.Helper()

	e := env.engine
	key := []byte("k")
	e.Set(key, []byte("v"))
	require.True(t, e.Expire(key, 10*time.Millisecond))
	require.True(t, e.Expire(key, time.Hour), "Expire must overwrite previous TTL")

	env.advance(30 * time.Millisecond)
	_, ok := e.Get(key)
	assert.True(t, ok, "key must survive after TTL extension")
}

func testExpireBoundary(t *testing.T, env contractEnv) {
	t.Helper()
	if env.clock == nil {
		t.Skip("deterministic boundary checks require an injectable clock")
	}

	e := env.engine
	const ttl = 10 * time.Millisecond

	t.Run("Get", func(t *testing.T) {
		key := []byte("boundary-get")
		e.Set(key, []byte("v"))
		require.True(t, e.Expire(key, ttl))

		env.advance(ttl - time.Nanosecond)
		_, ok := e.Get(key)
		assert.True(t, ok, "key must be live before the deadline")

		env.advance(time.Nanosecond)
		_, ok = e.Get(key)
		assert.True(t, ok, "key must be live at the exact deadline")

		env.advance(time.Nanosecond)
		_, ok = e.Get(key)
		assert.False(t, ok, "key must be expired after the deadline")
	})

	t.Run("Exists", func(t *testing.T) {
		key := []byte("boundary-exists")
		e.Set(key, []byte("v"))
		require.True(t, e.Expire(key, ttl))

		env.advance(ttl - time.Nanosecond)
		assert.Equal(t, 1, e.Exists(key), "key must be live before the deadline")

		env.advance(time.Nanosecond)
		assert.Equal(t, 1, e.Exists(key), "key must be live at the exact deadline")

		env.advance(time.Nanosecond)
		assert.Zero(t, e.Exists(key), "key must be expired after the deadline")
	})

	t.Run("Ttl", func(t *testing.T) {
		key := []byte("boundary-ttl")
		e.Set(key, []byte("v"))
		require.True(t, e.Expire(key, ttl))

		env.advance(ttl - time.Nanosecond)
		remaining, state := e.Ttl(key)
		assert.Equal(t, storage.ExpiryExpiring, state, "key must be live before the deadline")
		assert.Equal(t, time.Nanosecond, remaining)

		env.advance(time.Nanosecond)
		remaining, state = e.Ttl(key)
		assert.Equal(t, storage.ExpiryExpiring, state, "key must be live at the exact deadline")
		assert.Zero(t, remaining)

		env.advance(time.Nanosecond)
		_, state = e.Ttl(key)
		assert.Equal(t, storage.ExpiryMissing, state, "key must be expired after the deadline")
	})

	t.Run("Keys", func(t *testing.T) {
		key := []byte("boundary-keys")
		e.Set(key, []byte("v"))
		require.True(t, e.Expire(key, ttl))

		env.advance(ttl - time.Nanosecond)
		assert.ElementsMatch(t, [][]byte{key}, e.Keys([]byte("boundary-keys")),
			"key must be live before the deadline")

		env.advance(time.Nanosecond)
		assert.ElementsMatch(t, [][]byte{key}, e.Keys([]byte("boundary-keys")),
			"key must be live at the exact deadline")

		env.advance(time.Nanosecond)
		assert.Empty(t, e.Keys([]byte("boundary-keys")), "key must be expired after the deadline")
	})

	t.Run("Persist", func(t *testing.T) {
		atDeadline := []byte("boundary-persist-at")
		afterDeadline := []byte("boundary-persist-after")
		e.Set(atDeadline, []byte("v"))
		e.Set(afterDeadline, []byte("v"))
		require.True(t, e.Expire(atDeadline, ttl))
		require.True(t, e.Expire(afterDeadline, ttl))

		env.advance(ttl - time.Nanosecond)
		assert.Equal(t, 1, e.Exists(atDeadline), "key must be live before the deadline")

		env.advance(time.Nanosecond)
		assert.True(t, e.Persist(atDeadline), "Persist at the exact deadline must succeed")

		env.advance(time.Nanosecond)
		assert.False(t, e.Persist(afterDeadline), "Persist after the deadline must fail")
	})
}

func testExistsMissing(t *testing.T, e storage.Engine) {
	t.Helper()

	assert.Zero(t, e.Exists([]byte("nope")))
}

func testExistsCountsLiveKeys(t *testing.T, e storage.Engine) {
	t.Helper()

	a := []byte("a")
	b := []byte{0x00, 0xFF}
	e.Set(a, []byte("1"))
	e.Set(b, []byte("2"))

	count := e.Exists(a, []byte("missing"), b, a)
	assert.Equal(t, 3, count, "live duplicate keys must each be counted")
}

func testExistsExcludesExpired(t *testing.T, env contractEnv) {
	t.Helper()

	e := env.engine
	live := []byte("live")
	expired := []byte("expired")
	e.Set(live, []byte("v"))
	e.Set(expired, []byte("v"))
	require.True(t, e.Expire(expired, 10*time.Millisecond))
	env.advance(20 * time.Millisecond)

	assert.Equal(t, 1, e.Exists(live, expired))
}

func testPersistMissing(t *testing.T, e storage.Engine) {
	t.Helper()

	assert.False(t, e.Persist([]byte("nope")))
}

func testPersistPersistent(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))

	assert.False(t, e.Persist(key), "a key without TTL must return false")
}

func testPersistRemovesTTL(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))
	require.True(t, e.Expire(key, time.Hour))

	assert.True(t, e.Persist(key))
	_, state := e.Ttl(key)
	assert.Equal(t, storage.ExpiryPersistent, state)
	assert.False(t, e.Persist(key), "a second PERSIST must return false")
}

func testPersistExpired(t *testing.T, env contractEnv) {
	t.Helper()

	e := env.engine
	key := []byte("k")
	e.Set(key, []byte("v"))
	require.True(t, e.Expire(key, 10*time.Millisecond))
	env.advance(20 * time.Millisecond)

	assert.False(t, e.Persist(key))
}

func testTTLMissing(t *testing.T, e storage.Engine) {
	t.Helper()

	_, state := e.Ttl([]byte("nope"))
	assert.Equal(t, storage.ExpiryMissing, state)
}

func testTTLPersistent(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))

	_, state := e.Ttl(key)
	assert.Equal(t, storage.ExpiryPersistent, state)
}

func testTTLExpiring(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))
	require.True(t, e.Expire(key, time.Hour))

	remaining, state := e.Ttl(key)
	assert.Equal(t, storage.ExpiryExpiring, state)
	assert.Greater(t, remaining, 59*time.Minute)
	assert.LessOrEqual(t, remaining, time.Hour)
}

func testTTLExpiredRemovesKey(t *testing.T, env contractEnv) {
	t.Helper()

	e := env.engine
	key := []byte("k")
	e.Set(key, []byte("v"))
	require.True(t, e.Expire(key, 10*time.Millisecond))
	env.advance(20 * time.Millisecond)

	_, state := e.Ttl(key)
	assert.Equal(t, storage.ExpiryMissing, state)
	assert.Zero(t, e.Len(), "TTL must lazily remove an expired key")
}

func testSetClearsTTL(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v1"))
	require.True(t, e.Expire(key, time.Hour))
	e.Set(key, []byte("v2"))

	_, state := e.Ttl(key)
	assert.Equal(t, storage.ExpiryPersistent, state)
}

func testLen(t *testing.T, e storage.Engine) {
	t.Helper()

	assert.Zero(t, e.Len(), "new engine must report Len=0")

	a := []byte("a")
	b := []byte("b")
	e.Set(a, []byte("1"))
	e.Set(b, []byte("2"))
	assert.Equal(t, 2, e.Len())

	e.Del(a)
	assert.Equal(t, 1, e.Len())

	// Overwriting must not change Len.
	e.Set(b, []byte("3"))
	assert.Equal(t, 1, e.Len(), "Set on existing key must not change Len")
}

func testSetCopiesInput(t *testing.T, e storage.Engine) {
	t.Helper()

	buf := []byte("v")
	key := []byte("k")
	e.Set(key, buf)
	buf[0] = 'X'

	got, _ := e.Get(key)
	assert.Equal(t, []byte("v"), got, "mutating caller's slice must not affect stored value")
}

func testSetCopiesKey(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))
	key[0] = 'X'

	got, ok := e.Get([]byte("k"))
	require.True(t, ok, "mutating the input key must not change the stored key")
	assert.Equal(t, []byte("v"), got)
}

func testGetCopiesOutput(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))
	got, _ := e.Get(key)
	got[0] = 'X'

	got2, _ := e.Get(key)
	assert.Equal(t, []byte("v"), got2, "mutating returned slice must not affect stored value")
}
