package mapengine

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newEngine() *MapEngine {
	return New()
}

func TestSetGet(t *testing.T) {
	e := newEngine()
	e.Set("k", []byte("v"))

	got, ok := e.Get("k")
	require.True(t, ok, "key should exist")
	assert.Equal(t, []byte("v"), got)
}

func TestGetMissing(t *testing.T) {
	e := newEngine()

	_, ok := e.Get("nope")
	assert.False(t, ok, "missing key should return ok=false")
}

func TestSetOverwrite(t *testing.T) {
	e := newEngine()
	e.Set("k", []byte("v1"))
	e.Set("k", []byte("v2"))

	got, ok := e.Get("k")
	require.True(t, ok)
	assert.Equal(t, []byte("v2"), got)
}

func TestDel(t *testing.T) {
	e := newEngine()
	e.Set("k", []byte("v"))

	assert.True(t, e.Del("k"), "first Del should return true")
	assert.False(t, e.Del("k"), "second Del should return false")

	_, ok := e.Get("k")
	assert.False(t, ok, "key should be gone after Del")
}

func TestDelMissing(t *testing.T) {
	e := newEngine()

	assert.False(t, e.Del("nope"))
}

func TestExpireThenGetAfterDeadline(t *testing.T) {
	e := newEngine()
	e.Set("k", []byte("v"))

	require.True(t, e.Expire("k", 20*time.Millisecond))

	_, ok := e.Get("k")
	require.True(t, ok, "key should still exist before deadline")

	time.Sleep(40 * time.Millisecond)

	_, ok = e.Get("k")
	assert.False(t, ok, "key should be expired")
}

func TestExpireMissing(t *testing.T) {
	e := newEngine()

	assert.False(t, e.Expire("nope", time.Second))
}

func TestExpireNonPositiveDeletes(t *testing.T) {
	e := newEngine()

	t.Run("zero ttl", func(t *testing.T) {
		e.Set("k", []byte("v"))
		require.True(t, e.Expire("k", 0))

		_, ok := e.Get("k")
		assert.False(t, ok)
	})

	t.Run("negative ttl", func(t *testing.T) {
		e.Set("k2", []byte("v"))
		require.True(t, e.Expire("k2", -time.Second))

		_, ok := e.Get("k2")
		assert.False(t, ok)
	})
}

func TestExpireResetsTTL(t *testing.T) {
	e := newEngine()
	e.Set("k", []byte("v"))

	e.Expire("k", 10*time.Millisecond)
	e.Expire("k", time.Hour)

	time.Sleep(30 * time.Millisecond)

	_, ok := e.Get("k")
	assert.True(t, ok, "key should survive after TTL extension")
}

func TestSetCopiesValue(t *testing.T) {
	e := newEngine()
	buf := []byte("v")
	e.Set("k", buf)

	buf[0] = 'X'

	got, _ := e.Get("k")
	assert.Equal(t, []byte("v"), got, "stored value should not be mutated through caller's slice")
}

func TestGetCopiesValue(t *testing.T) {
	e := newEngine()
	e.Set("k", []byte("v"))

	got, _ := e.Get("k")
	got[0] = 'X'

	got2, _ := e.Get("k")
	assert.Equal(t, []byte("v"), got2, "stored value should not be mutated through returned slice")
}

func TestLen(t *testing.T) {
	e := newEngine()

	assert.Zero(t, e.Len())

	e.Set("a", []byte("1"))
	e.Set("b", []byte("2"))
	assert.Equal(t, 2, e.Len())

	e.Del("a")
	assert.Equal(t, 1, e.Len())
}

// concurrency test
func TestConcurrentAccess(t *testing.T) {
	e := newEngine()
	const goroutines = 16
	const opsPerG = 100

	var wg sync.WaitGroup
	for g := range goroutines {
		wg.Go(func() {
			key := string(rune('a' + g%8))
			for i := range opsPerG {
				e.Set(key, []byte("v"))
				e.Get(key)
				e.Expire(key, time.Hour)
				if i%10 == 0 {
					e.Del(key)
				}
			}
		})
	}
	wg.Wait()
}

func TestConcurrentSameKey(t *testing.T) {
	e := newEngine()
	e.Set("k", []byte("v"))

	var wg sync.WaitGroup
	wg.Go(func() {
		for range 1000 {
			e.Get("k")
		}
	})
	wg.Go(func() {
		for range 1000 {
			e.Set("k", []byte("v"))
		}
	})
	wg.Wait()
}
