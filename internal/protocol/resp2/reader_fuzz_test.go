package resp2

import (
	"bytes"
	"reflect"
	"testing"
)

func valuesEqual(a, b Value) bool {
	return reflect.DeepEqual(a, b)
}

// FuzzReadValue: parser must never panic on arbitrary input.
// Round-trip is checked when parsing succeeds.
func FuzzReadValue(f *testing.F) {
	f.Add([]byte("+OK\r\n"))
	f.Add([]byte("-ERR bad\r\n"))
	f.Add([]byte(":123\r\n"))
	f.Add([]byte("$5\r\nhello\r\n"))
	f.Add([]byte("$-1\r\n"))
	f.Add([]byte("*2\r\n$3\r\nGET\r\n$3\r\nkey\r\n"))
	f.Add([]byte("*0\r\n"))
	f.Add([]byte("?bad\r\n"))

	f.Fuzz(func(t *testing.T, data []byte) {
		v, err := NewReader(bytes.NewReader(data)).ReadValue()
		if err != nil {
			return // malformed input is fine; we only care about panics
		}
		// If it parsed, re-serializing and re-parsing must yield the same value.
		var buf bytes.Buffer
		if err := NewWriter(&buf).WriteValue(v); err != nil {
			t.Fatalf("WriteValue after successful ReadValue: %v", err)
		}
		v2, err := NewReader(&buf).ReadValue()
		if err != nil {
			t.Fatalf("ReadValue of re-serialized value: %v", err)
		}
		if !valuesEqual(v, v2) {
			t.Fatalf("round-trip mismatch: %v != %v", v, v2)
		}
	})
}
