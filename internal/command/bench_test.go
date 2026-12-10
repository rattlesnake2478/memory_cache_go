package command_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
)

var benchmarkKeySizes = []int{8, 64, 1024}

// benchmarkKey returns a distinct binary-safe key of the requested size.
func benchmarkKey(size, id int) []byte {
	key := bytes.Repeat([]byte{'k'}, size)
	binary.LittleEndian.PutUint64(key[size-8:], uint64(id))
	return key
}

func benchmarkKeys(size, count int) [][]byte {
	keys := make([][]byte, count)
	for i := range keys {
		keys[i] = benchmarkKey(size, i+1)
	}
	return keys
}

// Benchmarks intentionally start at Registry.Dispatch. Its API remains stable
// while storage.Engine moves from string keys to byte keys, so the same
// benchmarks can be used for before/after comparisons.
//
// Arguments are built before the timed loop. The reported allocations therefore
// include command dispatch, key conversions, storage work, and RESP result
// construction, but exclude benchmark input setup.

func BenchmarkDispatchGetHit(b *testing.B) {
	for _, keySize := range benchmarkKeySizes {
		b.Run(fmt.Sprintf("key=%dB", keySize), func(b *testing.B) {
			r := newRegistry()
			args := [][]byte{benchmarkKey(keySize, 1)}
			value := []byte("v")
			r.Dispatch("SET", [][]byte{args[0], value})

			b.ReportAllocs()

			for b.Loop() {
				_ = r.Dispatch("GET", args)
			}
		})
	}
}

func BenchmarkDispatchGetMiss(b *testing.B) {
	for _, keySize := range benchmarkKeySizes {
		b.Run(fmt.Sprintf("key=%dB", keySize), func(b *testing.B) {
			r := newRegistry()
			args := [][]byte{benchmarkKey(keySize, 1)}

			b.ReportAllocs()

			for b.Loop() {
				_ = r.Dispatch("GET", args)
			}
		})
	}
}

func BenchmarkDispatchSet(b *testing.B) {
	for _, keySize := range benchmarkKeySizes {
		b.Run(fmt.Sprintf("key=%dB", keySize), func(b *testing.B) {
			r := newRegistry()
			args := [][]byte{benchmarkKey(keySize, 1), []byte("v")}

			b.ReportAllocs()

			for b.Loop() {
				_ = r.Dispatch("SET", args)
			}
		})
	}
}

func BenchmarkDispatchExpire(b *testing.B) {
	for _, keySize := range benchmarkKeySizes {
		b.Run(fmt.Sprintf("key=%dB", keySize), func(b *testing.B) {
			r := newRegistry()
			key := benchmarkKey(keySize, 1)
			r.Dispatch("SET", [][]byte{key, []byte("v")})
			args := [][]byte{key, []byte("3600")}

			b.ReportAllocs()

			for b.Loop() {
				_ = r.Dispatch("EXPIRE", args)
			}
		})
	}
}

// Missing keys keep the storage state stable without adding command setup to
// the timed loop. This isolates multi-key conversion and lookup overhead.
func BenchmarkDispatchDelMissing(b *testing.B) {
	for _, keyCount := range []int{1, 8, 64} {
		for _, keySize := range benchmarkKeySizes {
			name := fmt.Sprintf("keys=%d/key=%dB", keyCount, keySize)
			b.Run(name, func(b *testing.B) {
				r := newRegistry()
				args := benchmarkKeys(keySize, keyCount)

				b.ReportAllocs()

				for b.Loop() {
					_ = r.Dispatch("DEL", args)
				}
			})
		}
	}
}
