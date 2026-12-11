package mapengine

import (
	"bytes"
	"encoding/binary"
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

func BenchmarkExists(b *testing.B) {
	e := New()
	single := []byte("key")
	e.Set(single, []byte("v"))

	multiple := benchmarkMapKeys(64, 8)
	for _, key := range multiple {
		e.Set(key, []byte("v"))
	}

	tests := []struct {
		name string
		keys [][]byte
	}{
		{name: "missing", keys: [][]byte{[]byte("missing")}},
		{name: "single", keys: [][]byte{single}},
		{name: "multiple", keys: multiple},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()

			for b.Loop() {
				e.Exists(tt.keys...)
			}
		})
	}
}

func BenchmarkPersist(b *testing.B) {
	key := []byte("key")
	value := []byte("v")
	e := New()
	e.Set(key, value)

	b.Run("persistent", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			e.Persist(key)
		}
	})

	b.Run("missing", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			e.Persist([]byte("missing"))
		}
	})

	b.Run("expiring_with_setup", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			e.Set(key, value)
			e.Expire(key, time.Hour)
			e.Persist(key)
		}
	})
}

func BenchmarkTTL(b *testing.B) {
	key := []byte("key")
	value := []byte("v")

	b.Run("missing", func(b *testing.B) {
		e := New()
		b.ReportAllocs()

		for b.Loop() {
			e.Ttl([]byte("missing"))
		}
	})

	b.Run("persistent", func(b *testing.B) {
		e := New()
		e.Set(key, value)
		b.ReportAllocs()

		for b.Loop() {
			e.Ttl(key)
		}
	})

	b.Run("expiring", func(b *testing.B) {
		e := New()
		e.Set(key, value)
		e.Expire(key, time.Hour)
		b.ReportAllocs()

		for b.Loop() {
			e.Ttl(key)
		}
	})
}

func BenchmarkKeys(b *testing.B) {
	patterns := []struct {
		name    string
		pattern []byte
	}{
		{name: "all", pattern: []byte("*")},
		{name: "none", pattern: []byte("missing:*")},
	}

	for _, keyCount := range []int{100, 1000, 10000} {
		for _, keySize := range []int{8, 64} {
			for _, test := range patterns {
				name := fmt.Sprintf("keys=%d/key=%dB/match=%s", keyCount, keySize, test.name)
				b.Run(name, func(b *testing.B) {
					e := New()
					for _, key := range benchmarkMapKeys(keySize, keyCount) {
						e.Set(key, []byte("v"))
					}

					b.ReportAllocs()
					b.ReportMetric(float64(keyCount), "keys/op")
					b.ResetTimer()

					for b.Loop() {
						e.Keys(test.pattern)
					}
				})
			}
		}
	}
}

func BenchmarkLen(b *testing.B) {
	for _, keyCount := range []int{0, 100, 1000} {
		b.Run(fmt.Sprintf("keys=%d", keyCount), func(b *testing.B) {
			e := New()
			for _, key := range benchmarkMapKeys(8, keyCount) {
				e.Set(key, []byte("v"))
			}

			b.ReportAllocs()

			for b.Loop() {
				e.Len()
			}
		})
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

func benchmarkMapKeys(size, count int) [][]byte {
	keys := make([][]byte, count)
	for i := range keys {
		key := bytes.Repeat([]byte{'k'}, size)
		binary.LittleEndian.PutUint64(key[size-8:], uint64(i+1))
		keys[i] = key
	}
	return keys
}
