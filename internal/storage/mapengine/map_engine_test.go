package mapengine

import (
	"sync"
	"testing"
	"time"

	"github.com/rattlesnake2478/memory_cache_go/internal/storage"
)

func newEngine() *MapEngine {
	return New()
}

// concurrency test
func TestConcurrentAccess(t *testing.T) {
	e := newEngine()
	const goroutines = 16
	const opsPerG = 100

	var wg sync.WaitGroup
	for g := range goroutines {
		wg.Go(func() {
			key := []byte(string(rune('a' + g%8)))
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

func TestDefaultConstructorUsesSystemClock(t *testing.T) {
	e := New()
	key := []byte("k")
	e.Set(key, []byte("v"))
	if !e.Expire(key, time.Hour) {
		t.Fatal("Expire returned false")
	}

	remaining, state := e.Ttl(key)
	if state != storage.ExpiryExpiring {
		t.Fatalf("Ttl state = %v, want ExpiryExpiring", state)
	}
	if remaining <= 59*time.Minute || remaining > time.Hour {
		t.Fatalf("Ttl remaining = %v, want within (59m, 1h]", remaining)
	}
}

func TestWithClockControlsExpiration(t *testing.T) {
	start := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)

	t.Run("Get", func(t *testing.T) {
		e, clock := newFakeClockEngine(start)
		key := []byte("k")
		e.Set(key, []byte("v"))
		if !e.Expire(key, 10*time.Second) {
			t.Fatal("Expire returned false")
		}

		clock.Advance(10 * time.Second)
		if _, ok := e.Get(key); !ok {
			t.Fatal("key must be live at the exact deadline")
		}
		clock.Advance(time.Nanosecond)
		if _, ok := e.Get(key); ok {
			t.Fatal("key must be expired after the deadline")
		}
	})

	t.Run("Exists", func(t *testing.T) {
		e, clock := newFakeClockEngine(start)
		key := []byte("k")
		e.Set(key, []byte("v"))
		if !e.Expire(key, 10*time.Second) {
			t.Fatal("Expire returned false")
		}

		clock.Advance(10 * time.Second)
		if got := e.Exists(key); got != 1 {
			t.Fatalf("Exists at deadline = %d, want 1", got)
		}
		clock.Advance(time.Nanosecond)
		if got := e.Exists(key); got != 0 {
			t.Fatalf("Exists after deadline = %d, want 0", got)
		}
	})

	t.Run("Expire", func(t *testing.T) {
		e, clock := newFakeClockEngine(start)
		key := []byte("k")
		e.Set(key, []byte("v"))
		clock.Advance(5 * time.Second)
		if !e.Expire(key, 10*time.Second) {
			t.Fatal("Expire returned false")
		}

		clock.Advance(9 * time.Second)
		remaining, state := e.Ttl(key)
		if state != storage.ExpiryExpiring || remaining != time.Second {
			t.Fatalf("Ttl after elapsed time = (%v, %v), want (1s, ExpiryExpiring)", remaining, state)
		}
		clock.Advance(2 * time.Second)
		if _, ok := e.Get(key); ok {
			t.Fatal("key must expire relative to the injected clock")
		}
	})

	t.Run("ExpireNonPositive", func(t *testing.T) {
		e, _ := newFakeClockEngine(start)
		for _, ttl := range []time.Duration{0, -time.Second} {
			key := []byte("k" + ttl.String())
			e.Set(key, []byte("v"))
			if !e.Expire(key, ttl) {
				t.Fatalf("Expire(%v) returned false, want true for live key", ttl)
			}
			if _, ok := e.Get(key); ok {
				t.Fatalf("key must be deleted immediately for non-positive ttl %v", ttl)
			}
		}
	})

	t.Run("Ttl", func(t *testing.T) {
		e, clock := newFakeClockEngine(start)
		key := []byte("k")
		e.Set(key, []byte("v"))
		if !e.Expire(key, 10*time.Second) {
			t.Fatal("Expire returned false")
		}

		remaining, state := e.Ttl(key)
		if state != storage.ExpiryExpiring || remaining != 10*time.Second {
			t.Fatalf("Ttl before deadline = (%v, %v), want (10s, ExpiryExpiring)", remaining, state)
		}

		clock.Advance(10 * time.Second)
		remaining, state = e.Ttl(key)
		if state != storage.ExpiryExpiring || remaining != 0 {
			t.Fatalf("Ttl at deadline = (%v, %v), want (0s, ExpiryExpiring)", remaining, state)
		}
		clock.Advance(time.Nanosecond)
		remaining, state = e.Ttl(key)
		if state != storage.ExpiryMissing || remaining != 0 {
			t.Fatalf("Ttl after deadline = (%v, %v), want (0s, ExpiryMissing)", remaining, state)
		}
	})

	t.Run("Persist", func(t *testing.T) {
		e, clock := newFakeClockEngine(start)
		atDeadline := []byte("at-deadline")
		afterDeadline := []byte("after-deadline")
		e.Set(atDeadline, []byte("v"))
		e.Set(afterDeadline, []byte("v"))
		if !e.Expire(atDeadline, 10*time.Second) || !e.Expire(afterDeadline, 10*time.Second) {
			t.Fatal("Expire returned false")
		}

		clock.Advance(10 * time.Second)
		if !e.Persist(atDeadline) {
			t.Fatal("Persist at deadline = false, want true")
		}
		clock.Advance(time.Nanosecond)
		if e.Persist(afterDeadline) {
			t.Fatal("Persist after deadline = true, want false")
		}
		if _, ok := e.Get(afterDeadline); ok {
			t.Fatal("Persist must lazily remove the expired key")
		}
		if got := e.Len(); got != 1 {
			t.Fatalf("Len after Persist cleanup = %d, want 1", got)
		}
	})

	t.Run("Keys", func(t *testing.T) {
		e, clock := newFakeClockEngine(start)
		key := []byte("k")
		e.Set(key, []byte("v"))
		if !e.Expire(key, 10*time.Second) {
			t.Fatal("Expire returned false")
		}

		clock.Advance(10 * time.Second)
		if got := e.Keys([]byte("*")); len(got) != 1 {
			t.Fatalf("Keys at deadline returned %d keys, want 1", len(got))
		}
		clock.Advance(time.Nanosecond)
		if got := e.Keys([]byte("*")); len(got) != 0 {
			t.Fatalf("Keys after deadline returned %d keys, want 0", len(got))
		}
	})
}

func newFakeClockEngine(start time.Time) (*MapEngine, *storage.FakeClock) {
	clock := storage.NewFakeClock(start)
	return New(WithClock(clock)), clock
}

func TestConstructorOptionEdgeCases(t *testing.T) {
	t.Run("nil option", func(t *testing.T) {
		e := New(nil)
		key := []byte("k")
		e.Set(key, []byte("v"))
		if got, ok := e.Get(key); !ok || string(got) != "v" {
			t.Fatalf("Get after Set = (%q, %v), want (\"v\", true)", got, ok)
		}
	})

	t.Run("nil clock keeps system clock", func(t *testing.T) {
		e := New(WithClock(nil))
		key := []byte("k")
		e.Set(key, []byte("v"))
		if !e.Expire(key, time.Hour) {
			t.Fatal("Expire returned false")
		}
		remaining, state := e.Ttl(key)
		if state != storage.ExpiryExpiring {
			t.Fatalf("Ttl state = %v, want ExpiryExpiring", state)
		}
		if remaining <= 59*time.Minute || remaining > time.Hour {
			t.Fatalf("Ttl remaining = %v, want within (59m, 1h]", remaining)
		}
	})
}

func TestConcurrentFakeClockAndStorageOperations(t *testing.T) {
	clock := storage.NewFakeClock(time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC))
	e := New(WithClock(clock))

	var wg sync.WaitGroup
	wg.Go(func() {
		for range 1000 {
			clock.Advance(time.Millisecond)
		}
	})
	for g := range 8 {
		wg.Go(func() {
			key := []byte(string(rune('a' + g%4)))
			for i := range 100 {
				e.Set(key, []byte("v"))
				e.Get(key)
				e.Expire(key, time.Hour)
				e.Exists(key)
				e.Ttl(key)
				e.Keys([]byte("*"))
				e.Persist(key)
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
	key := []byte("k")
	e.Set(key, []byte("v"))

	var wg sync.WaitGroup
	wg.Go(func() {
		for range 1000 {
			e.Get(key)
		}
	})
	wg.Go(func() {
		for range 1000 {
			e.Set(key, []byte("v"))
		}
	})
	wg.Wait()
}
