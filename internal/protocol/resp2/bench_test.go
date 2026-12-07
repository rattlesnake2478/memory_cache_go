package resp2

import (
	"bytes"
	"strconv"
	"testing"
)

// --- Serialization (WriteTo) ---

func BenchmarkWriteSimpleString(b *testing.B) {
	v := SimpleStringValue{s: "OK"}
	var buf bytes.Buffer
	w := NewWriter(&buf)
	b.ReportAllocs()

	for b.Loop() {
		buf.Reset()
		_ = w.WriteValue(v)
	}
}

func BenchmarkWriteInteger(b *testing.B) {
	v := IntegerValue{n: 42}
	var buf bytes.Buffer
	w := NewWriter(&buf)
	b.ReportAllocs()

	for b.Loop() {
		buf.Reset()
		_ = w.WriteValue(v)
	}
}

func BenchmarkWriteBulkString(b *testing.B) {
	for _, size := range []int{8, 64, 1024, 64 * 1024} {
		b.Run(sizeName(size), func(b *testing.B) {
			v := BulkStringValue{b: bytes.Repeat([]byte("x"), size)}
			var buf bytes.Buffer
			w := NewWriter(&buf)
			b.ReportAllocs()

			for b.Loop() {
				buf.Reset()
				_ = w.WriteValue(v)
			}
		})
	}
}

func BenchmarkWriteArray(b *testing.B) {
	v := ArrayValue{items: []Value{
		BulkString([]byte("GET")),
		BulkString([]byte("key")),
	}}
	var buf bytes.Buffer
	w := NewWriter(&buf)
	b.ReportAllocs()

	for b.Loop() {
		buf.Reset()
		_ = w.WriteValue(v)
	}
}

// --- Parsing (ReadValue) ---

const benchBatch = 1000

func BenchmarkReadSimpleString(b *testing.B) {
	data := bytes.Repeat([]byte("+OK\r\n"), benchBatch)

	b.ReportAllocs()
	b.SetBytes(int64(len(data)))

	for i := 0; b.Loop(); i++ {
		r := NewReader(bytes.NewReader(data))
		for j := range benchBatch {
			if _, err := r.ReadValue(); err != nil {
				b.Fatalf("iter %d, value %d: %v", i, j, err)
			}
		}
	}
}

func BenchmarkReadInteger(b *testing.B) {
	data := bytes.Repeat([]byte(":1234567\r\n"), benchBatch)

	b.ReportAllocs()
	b.SetBytes(int64(len(data)))

	for i := 0; b.Loop(); i++ {
		r := NewReader(bytes.NewReader(data))
		for j := range benchBatch {
			if _, err := r.ReadValue(); err != nil {
				b.Fatalf("iter %d, value %d: %v", i, j, err)
			}
		}
	}

}

func BenchmarkReadBulkString(b *testing.B) {
	for _, size := range []int{8, 64, 1024, 64 * 1024} {
		b.Run(sizeName(size), func(b *testing.B) {
			payload := bytes.Repeat([]byte("x"), size)

			// Build one "$<n>\r\n<payload>\r\n" frame, then repeat it.
			var frame bytes.Buffer
			frame.WriteByte('$')
			frame.WriteString(strconv.Itoa(size))
			frame.WriteString("\r\n")
			frame.Write(payload)
			frame.WriteString("\r\n")

			data := bytes.Repeat(frame.Bytes(), benchBatch)

			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				r := NewReader(bytes.NewReader(data))
				for j := 0; j < benchBatch; j++ {
					if _, err := r.ReadValue(); err != nil {
						b.Fatalf("iter %d, value %d: %v", i, j, err)
					}
				}
			}
		})
	}
}

func BenchmarkReadArray(b *testing.B) {
	data := []byte("*2\r\n$3\r\nGET\r\n$3\r\nkey\r\n")
	b.ReportAllocs()
	b.SetBytes(int64(len(data)))

	for b.Loop() {
		r := NewReader(bytes.NewReader(data))
		_, _ = r.ReadValue()
	}
}

// --- Pipeline: many commands from one stream ---

// Realistic server workload: read N commands back-to-back from a single
// stream without re-creating the Reader. This measures steady-state cost.
func BenchmarkReadPipelined(b *testing.B) {
	const cmd = "*2\r\n$3\r\nGET\r\n$3\r\nkey\r\n"
	const pipeline = 1000
	data := bytes.Repeat([]byte(cmd), pipeline)

	b.ReportAllocs()
	b.SetBytes(int64(len(data)))

	for b.Loop() {
		r := NewReader(bytes.NewReader(data))
		for j := range pipeline {
			if _, err := r.ReadValue(); err != nil {
				b.Fatalf("read %d: %v", j, err)
			}
		}
	}
}

// --- Round-trip ---

func BenchmarkRoundTripBulk(b *testing.B) {
	for _, size := range []int{64, 1024} {
		b.Run(sizeName(size), func(b *testing.B) {
			v := BulkStringValue{b: bytes.Repeat([]byte("x"), size)}
			b.ReportAllocs()

			for b.Loop() {
				var buf bytes.Buffer
				_ = NewWriter(&buf).WriteValue(v)
				r := NewReader(&buf)
				_, _ = r.ReadValue()
			}
		})
	}
}

// --- Helpers ---

func sizeName(n int) string {
	switch {
	case n < 1024:
		return itoa(n) + "B"
	case n < 1024*1024:
		return itoa(n/1024) + "KB"
	default:
		return itoa(n/(1024*1024)) + "MB"
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func appendInt(dst []byte, n int64) []byte {
	if n == 0 {
		return append(dst, '0')
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var tmp [20]byte
	i := len(tmp)
	for n > 0 {
		i--
		tmp[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		tmp[i] = '-'
	}
	return append(dst, tmp[i:]...)
}
