package mapengine

import (
	"sync"
	"testing"
	"time"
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
