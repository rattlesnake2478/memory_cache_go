package mapengine

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

// Different values are required to check copying overhead
var benchSizes = []int{8, 64, 1024}

// sequentional operations
func BenchmarkSet(b *testing.B) {
	for _, size := range benchSizes {
		b.Run(fmt.Sprintf("size=%d", size), func(b *testing.B) {
			e := New()
			key := []byte("key")
			val := make([]byte, size)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				e.Set(key, val)
			}
		})
	}
}

func BenchmarkGet(b *testing.B) {
	for _, size := range benchSizes {
		b.Run(fmt.Sprintf("size=%d", size), func(b *testing.B) {
			e := New()
			key := []byte("key")
			val := make([]byte, size)
			e.Set(key, val)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				e.Get(key)
			}
		})
	}
}

func BenchmarkGetMissing(b *testing.B) {
	e := New()
	key := []byte("nope")
	b.ReportAllocs()

	for b.Loop() {
		e.Get(key)
	}
}

func BenchmarkDel(b *testing.B) {
	e := New()
	key := []byte("key")
	b.ReportAllocs()

	for b.Loop() {
		e.Set(key, []byte("v"))
		e.Del(key)
	}
}

func BenchmarkExpire(b *testing.B) {
	e := New()
	key := []byte("key")
	e.Set(key, []byte("v"))
	b.ReportAllocs()

	for b.Loop() {
		e.Expire(key, time.Hour)
	}
}

// Get on expired - check that lazy-check is costly
func BenchmarkGetExpired(b *testing.B) {
	e := New()
	key := []byte("key")
	e.Set(key, []byte("v"))
	e.Expire(key, time.Nanosecond)
	time.Sleep(time.Millisecond)
	b.ReportAllocs()

	for b.Loop() {
		e.Get(key)
	}
}

// Parallel operations
// Different keys vs one key - check RWMutex overhead
func BenchmarkSetParallelDifferentKeys(b *testing.B) {
	e := New()
	val := []byte("v")
	var counter atomic.Uint64
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		id := counter.Add(1)
		key := []byte(fmt.Sprintf("key-%d", id))
		for pb.Next() {
			e.Set(key, val)
		}
	})
}

func BenchmarkSetParallelSameKey(b *testing.B) {
	e := New()
	key := []byte("key")
	val := []byte("v")
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			e.Set(key, val)
		}
	})
}

func BenchmarkGetParallel(b *testing.B) {
	e := New()
	key := []byte("key")
	e.Set(key, []byte("v"))
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			e.Get(key)
		}
	})
}

func BenchmarkMixedParallel(b *testing.B) {
	e := New()
	key := []byte("key")
	val := []byte("v")
	var n atomic.Uint64
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			i := n.Add(1)
			switch i % 10 {
			case 0:
				e.Set(key, val)
			case 1:
				e.Del(key)
			default:
				e.Get(key)
			}
		}
	})
}
