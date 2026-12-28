package storage

import (
	"sync"
	"testing"
	"time"
)

func TestFakeClockNowAndAdvance(t *testing.T) {
	start := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	clock := NewFakeClock(start)

	if got := clock.Now(); !got.Equal(start) {
		t.Fatalf("Now() = %v, want %v", got, start)
	}

	clock.Advance(1500 * time.Millisecond)
	want := start.Add(1500 * time.Millisecond)
	if got := clock.Now(); !got.Equal(want) {
		t.Fatalf("Now() after advance = %v, want %v", got, want)
	}
}

func TestFakeClockConcurrentAccess(t *testing.T) {
	start := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	clock := NewFakeClock(start)

	const goroutines = 8
	const iterations = 100
	var wg sync.WaitGroup

	for range goroutines {
		wg.Go(func() {
			for range iterations {
				clock.Advance(time.Millisecond)
				_ = clock.Now()
			}
		})
	}
	wg.Wait()

	want := start.Add(goroutines * iterations * time.Millisecond)
	if got := clock.Now(); !got.Equal(want) {
		t.Fatalf("Now() after concurrent advances = %v, want %v", got, want)
	}
}

func TestSystemClockUsesWallTime(t *testing.T) {
	before := time.Now()
	got := SystemClock{}.Now()
	after := time.Now()

	if got.Before(before) || got.After(after) {
		t.Fatalf("SystemClock.Now() = %v, want between %v and %v", got, before, after)
	}
}
