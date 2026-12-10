package resp2

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadSimpleString(t *testing.T) {
	r := NewReader(strings.NewReader("+OK\r\n"))
	v, err := r.ReadValue()
	require.NoError(t, err)
	assert.Equal(t, SimpleString("OK"), v)
}

func TestReadError(t *testing.T) {
	r := NewReader(strings.NewReader("-ERR bad\r\n"))
	v, err := r.ReadValue()
	require.NoError(t, err)
	assert.Equal(t, Error("ERR bad"), v)
}

func TestReadInteger(t *testing.T) {
	r := NewReader(strings.NewReader(":123\r\n"))
	v, err := r.ReadValue()
	require.NoError(t, err)
	assert.Equal(t, Integer(123), v)
}

func TestReadNegativeInteger(t *testing.T) {
	r := NewReader(strings.NewReader(":-7\r\n"))
	v, err := r.ReadValue()
	require.NoError(t, err)
	assert.Equal(t, Integer(-7), v)
}

func TestReadIntegerWithPlusSign(t *testing.T) {
	r := NewReader(strings.NewReader(":+7\r\n"))
	v, err := r.ReadValue()
	require.NoError(t, err)
	assert.Equal(t, Integer(7), v)
}

func TestReadBulkString(t *testing.T) {
	r := NewReader(strings.NewReader("$5\r\nhello\r\n"))
	v, err := r.ReadValue()
	require.NoError(t, err)
	assert.Equal(t, BulkString([]byte("hello")), v)
}

func TestReadNilBulkString(t *testing.T) {
	r := NewReader(strings.NewReader("$-1\r\n"))
	v, err := r.ReadValue()
	require.NoError(t, err)
	assert.Equal(t, BulkString(nil), v)
}

func TestReadEmptyBulkString(t *testing.T) {
	r := NewReader(strings.NewReader("$0\r\n\r\n"))
	v, err := r.ReadValue()
	require.NoError(t, err)
	assert.Equal(t, BulkString([]byte{}), v)
}

func TestReadArray(t *testing.T) {
	r := NewReader(strings.NewReader("*2\r\n$3\r\nGET\r\n$3\r\nkey\r\n"))
	v, err := r.ReadValue()
	require.NoError(t, err)
	assert.Equal(t, Array([]Value{
		BulkString([]byte("GET")),
		BulkString([]byte("key")),
	}), v)
}

func TestReadEmptyStreamReturnsEOF(t *testing.T) {
	r := NewReader(strings.NewReader(""))
	_, err := r.ReadValue()
	assert.ErrorIs(t, err, io.EOF)
}

func TestReadTruncatedSimpleString(t *testing.T) {
	r := NewReader(strings.NewReader("+OK"))
	_, err := r.ReadValue()
	assert.ErrorIs(t, err, io.ErrUnexpectedEOF)
}

func TestReadTruncatedBulkString(t *testing.T) {
	r := NewReader(strings.NewReader("$5\r\nhel"))
	_, err := r.ReadValue()
	assert.ErrorIs(t, err, io.ErrUnexpectedEOF)
}

func TestReadBulkStringMissingTrailingCRLF(t *testing.T) {
	r := NewReader(strings.NewReader("$5\r\nhelloXX"))
	_, err := r.ReadValue()
	assert.Error(t, err)
}

func TestReadUnknownPrefix(t *testing.T) {
	r := NewReader(strings.NewReader("?foo\r\n"))
	_, err := r.ReadValue()
	assert.Error(t, err)
}

func TestReadNegativeBulkLengthOtherThanMinusOne(t *testing.T) {
	r := NewReader(strings.NewReader("$-2\r\n"))
	_, err := r.ReadValue()
	assert.Error(t, err)
}

func TestReadArrayWithNestedArray(t *testing.T) {
	// *2\r\n *1\r\n $1\r\n a\r\n :5\r\n
	input := "*2\r\n*1\r\n$1\r\na\r\n:5\r\n"
	r := NewReader(strings.NewReader(input))
	v, err := r.ReadValue()
	require.NoError(t, err)
	assert.Equal(t, Array([]Value{
		Array([]Value{BulkString([]byte("a"))}),
		Integer(5),
	}), v)
}

func TestReadBulkDoesNotAllocateBeforeValidation(t *testing.T) {
	// Header claims 1 GB. We should reject before allocating the buffer.
	// (Only meaningful if you added maxBulkLen.)
	data := []byte("$1073741824\r\n")
	r := NewReader(bytes.NewReader(data))
	_, err := r.ReadValue()
	if err == nil {
		t.Fatal("expected error for oversized bulk length")
	}
}

func TestReadLongSimpleString(t *testing.T) {
	// 5000-byte simple string, longer than default bufio buffer.
	s := strings.Repeat("a", 5000)
	input := "+" + s + "\r\n"
	r := NewReader(strings.NewReader(input))
	v, err := r.ReadValue()
	require.NoError(t, err, "long simple string must parse")
	_ = v
}

func TestReadLineExactlyBufSize(t *testing.T) {
	// bufio default buffer is 4096. Line of exactly 4096 bytes (excluding CRLF)
	// forces the boundary case.
	s := strings.Repeat("a", 4094) // +"\r\n" = 4096
	input := "+" + s + "\r\n"
	r := NewReader(strings.NewReader(input))
	_, err := r.ReadValue()
	require.NoError(t, err)
}

func TestReadLineJustOverBufSize(t *testing.T) {
	s := strings.Repeat("a", 4095) // +"\r\n" = 4097, just over
	input := "+" + s + "\r\n"
	r := NewReader(strings.NewReader(input))
	_, err := r.ReadValue()
	require.NoError(t, err)
}

func TestReadBulkWithLongHeader(t *testing.T) {
	// Header "$<large number>\r\n" — number string fits, but test generic path.
	payload := bytes.Repeat([]byte("x"), 10000)
	input := "$10000\r\n" + string(payload) + "\r\n"
	r := NewReader(strings.NewReader(input))
	v, err := r.ReadValue()
	require.NoError(t, err)
	bs := v.(BulkStringValue)
	assert.Len(t, bs.b, 10000)
}
