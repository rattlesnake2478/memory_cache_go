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

// RunContractTests runs the full Engine contract against the implementation
// produced by newEngine. Call it from your implementation's _test.go file.
func RunContractTests(t *testing.T, newEngine func() storage.Engine) {
	t.Helper()

	t.Run("GetMissing", func(t *testing.T) {
		testGetMissing(t, newEngine())
	})
	t.Run("SetGet", func(t *testing.T) {
		testSetGet(t, newEngine())
	})
	t.Run("SetOverwrite", func(t *testing.T) {
		testSetOverwrite(t, newEngine())
	})
	t.Run("SetEmptyValue", func(t *testing.T) {
		testSetEmptyValue(t, newEngine())
	})
	t.Run("KeysEmpty", func(t *testing.T) {
		testKeysEmpty(t, newEngine())
	})
	t.Run("KeysPatterns", func(t *testing.T) {
		testKeysPatterns(t, newEngine())
	})
	t.Run("KeysExcludeExpired", func(t *testing.T) {
		testKeysExcludeExpired(t, newEngine())
	})
	t.Run("KeysCopyOutput", func(t *testing.T) {
		testKeysCopyOutput(t, newEngine())
	})
	t.Run("BinaryKey", func(t *testing.T) {
		testBinaryKey(t, newEngine())
	})
	t.Run("Del", func(t *testing.T) {
		testDel(t, newEngine())
	})
	t.Run("DelMissing", func(t *testing.T) {
		testDelMissing(t, newEngine())
	})
	t.Run("DelMultiple", func(t *testing.T) {
		testDelMultiple(t, newEngine())
	})
	t.Run("DelDuplicateKeys", func(t *testing.T) {
		testDelDuplicateKeys(t, newEngine())
	})
	t.Run("DelNoKeys", func(t *testing.T) {
		testDelNoKeys(t, newEngine())
	})
	t.Run("ExpireThenGetAfterDeadline", func(t *testing.T) {
		testExpireThenGetAfterDeadline(t, newEngine())
	})
	t.Run("ExpireMissing", func(t *testing.T) {
		testExpireMissing(t, newEngine())
	})
	t.Run("ExpireNonPositiveDeletes", func(t *testing.T) {
		testExpireNonPositiveDeletes(t, newEngine())
	})
	t.Run("ExpireResetsTTL", func(t *testing.T) {
		testExpireResetsTTL(t, newEngine())
	})
	t.Run("ExistsMissing", func(t *testing.T) {
		testExistsMissing(t, newEngine())
	})
	t.Run("ExistsCountsLiveKeys", func(t *testing.T) {
		testExistsCountsLiveKeys(t, newEngine())
	})
	t.Run("ExistsExcludesExpired", func(t *testing.T) {
		testExistsExcludesExpired(t, newEngine())
	})
	t.Run("PersistMissing", func(t *testing.T) {
		testPersistMissing(t, newEngine())
	})
	t.Run("PersistPersistent", func(t *testing.T) {
		testPersistPersistent(t, newEngine())
	})
	t.Run("PersistRemovesTTL", func(t *testing.T) {
		testPersistRemovesTTL(t, newEngine())
	})
	t.Run("PersistExpired", func(t *testing.T) {
		testPersistExpired(t, newEngine())
	})
	t.Run("TTLMissing", func(t *testing.T) {
		testTTLMissing(t, newEngine())
	})
	t.Run("TTLPersistent", func(t *testing.T) {
		testTTLPersistent(t, newEngine())
	})
	t.Run("TTLExpiring", func(t *testing.T) {
		testTTLExpiring(t, newEngine())
	})
	t.Run("TTLExpiredRemovesKey", func(t *testing.T) {
		testTTLExpiredRemovesKey(t, newEngine())
	})
	t.Run("SetClearsTTL", func(t *testing.T) {
		testSetClearsTTL(t, newEngine())
	})
	t.Run("Len", func(t *testing.T) {
		testLen(t, newEngine())
	})
	t.Run("SetCopiesInput", func(t *testing.T) {
		testSetCopiesInput(t, newEngine())
	})
	t.Run("SetCopiesKey", func(t *testing.T) {
		testSetCopiesKey(t, newEngine())
	})
	t.Run("GetCopiesOutput", func(t *testing.T) {
		testGetCopiesOutput(t, newEngine())
	})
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

func testKeysExcludeExpired(t *testing.T, e storage.Engine) {
	t.Helper()

	live := []byte("live")
	expired := []byte("expired")
	e.Set(live, []byte("v"))
	e.Set(expired, []byte("v"))
	require.True(t, e.Expire(expired, 10*time.Millisecond))
	time.Sleep(20 * time.Millisecond)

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

func testExpireThenGetAfterDeadline(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))
	require.True(t, e.Expire(key, 20*time.Millisecond))

	_, ok := e.Get(key)
	require.True(t, ok, "key must still be present before TTL deadline")

	time.Sleep(40 * time.Millisecond)

	_, ok = e.Get(key)
	assert.False(t, ok, "key must be gone after TTL deadline")
}

func testExpireMissing(t *testing.T, e storage.Engine) {
	t.Helper()

	assert.False(t, e.Expire([]byte("nope"), time.Second), "Expire on missing key must return false")
}

func testExpireNonPositiveDeletes(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))
	require.True(t, e.Expire(key, 0))
	_, ok := e.Get(key)
	assert.False(t, ok, "Expire(0) must delete the key")

	key2 := []byte("k2")
	e.Set(key2, []byte("v"))
	require.True(t, e.Expire(key2, -time.Second))
	_, ok = e.Get(key2)
	assert.False(t, ok, "Expire(negative) must delete the key")
}

func testExpireResetsTTL(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))
	require.True(t, e.Expire(key, 10*time.Millisecond))
	require.True(t, e.Expire(key, time.Hour), "Expire must overwrite previous TTL")

	time.Sleep(30 * time.Millisecond)
	_, ok := e.Get(key)
	assert.True(t, ok, "key must survive after TTL extension")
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

func testExistsExcludesExpired(t *testing.T, e storage.Engine) {
	t.Helper()

	live := []byte("live")
	expired := []byte("expired")
	e.Set(live, []byte("v"))
	e.Set(expired, []byte("v"))
	require.True(t, e.Expire(expired, 10*time.Millisecond))
	time.Sleep(20 * time.Millisecond)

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

func testPersistExpired(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))
	require.True(t, e.Expire(key, 10*time.Millisecond))
	time.Sleep(20 * time.Millisecond)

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

func testTTLExpiredRemovesKey(t *testing.T, e storage.Engine) {
	t.Helper()

	key := []byte("k")
	e.Set(key, []byte("v"))
	require.True(t, e.Expire(key, 10*time.Millisecond))
	time.Sleep(20 * time.Millisecond)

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
