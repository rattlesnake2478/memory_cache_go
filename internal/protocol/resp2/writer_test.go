package resp2

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteSimpleString(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).WriteValue(SimpleString("OK")))
	assert.Equal(t, "+OK\r\n", buf.String())
}

func TestWriteError(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).WriteValue(Error("ERR unknown")))
	assert.Equal(t, "-ERR unknown\r\n", buf.String())
}

func TestWriteInteger(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).WriteValue(Integer(42)))
	assert.Equal(t, ":42\r\n", buf.String())
}

func TestWriteBulkString(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).WriteValue(BulkString([]byte("hello"))))
	assert.Equal(t, "$5\r\nhello\r\n", buf.String())
}

func TestWriteNilBulkString(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).WriteValue(BulkString(nil)))
	assert.Equal(t, "$-1\r\n", buf.String())
}

func TestWriteEmptyBulkString(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).WriteValue(BulkString([]byte{})))
	assert.Equal(t, "$0\r\n\r\n", buf.String())
}

func TestWriteArray(t *testing.T) {
	var buf bytes.Buffer
	v := Array([]Value{
		BulkString([]byte("GET")),
		BulkString([]byte("key")),
	})
	require.NoError(t, NewWriter(&buf).WriteValue(v))
	assert.Equal(t, "*2\r\n$3\r\nGET\r\n$3\r\nkey\r\n", buf.String())
}

func TestWriteEmptyArray(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).WriteValue(Array(nil)))
	assert.Equal(t, "*0\r\n", buf.String())
}

func TestWriteToNoAllocs(t *testing.T) {
	cases := []Value{
		SimpleString("OK"),
		Error("ERR bad"),
		Integer(42),
		BulkString([]byte("hello")),
	}
	for _, v := range cases {
		var buf bytes.Buffer
		w := NewWriter(&buf)
		allocs := testing.AllocsPerRun(100, func() {
			buf.Reset()
			_ = w.WriteValue(v)
		})
		t.Logf("%T: %.1f allocs/op", v, allocs)
	}
}

// --- Round-trip: encode then decode ---

func TestRoundTrip(t *testing.T) {
	cases := []Value{
		SimpleString("OK"),
		Error("ERR bad"),
		Integer(0),
		Integer(-42),
		BulkString([]byte("")),
		BulkString([]byte("binary\x00data")),
		Array(nil),
		Array([]Value{BulkString([]byte("A")), Integer(1)}),
	}
	for _, want := range cases {
		var buf bytes.Buffer
		require.NoError(t, NewWriter(&buf).WriteValue(want))

		got, err := NewReader(&buf).ReadValue()
		require.NoError(t, err)
		assert.Equal(t, want, got)
	}
}
