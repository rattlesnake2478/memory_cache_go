package resp2

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
)

const maxBulkLen = 512 * 1024 * 1024 // 512 MB, like Redis default
const maxArrayLen = 1024 * 1024

type Reader struct {
	br *bufio.Reader
}

func NewReader(r io.Reader) *Reader {
	if br, ok := r.(*bufio.Reader); ok {
		return &Reader{br: br}
	}
	return &Reader{br: bufio.NewReader(r)}
}

// ReadValue reads one complete RESP2 value from the underlying reader.
func (r *Reader) ReadValue() (Value, error) {
	prefix, err := r.br.ReadByte()
	if err != nil {
		return nil, err
	}

	switch prefix {
	case '+':
		return r.readSimpleString()
	case '-':
		return r.readError()
	case ':':
		return r.readInteger()
	case '$':
		return r.readBulkString()
	case '*':
		return r.readArray()
	default:
		return nil, fmt.Errorf("protocol: unexpected prefix %q", prefix)
	}
}

// readLine reads a single line terminated by CRLF and returns it without
// the trailing CRLF. The returned slice is only valid until the next read
// from the underlying bufio.Reader — callers must copy it if they need to
// retain it beyond the immediate parsing step.
//
// Lines longer than the bufio buffer are supported (slow path allocates).
func (r *Reader) readLine() ([]byte, error) {
	line, err := r.br.ReadSlice('\n')
	if err == nil {
		// Fast path: line fit in buffer.
		if len(line) < 2 || line[len(line)-2] != '\r' {
			return nil, fmt.Errorf("protocol: malformed line")
		}
		return line[:len(line)-2], nil
	}
	if err != bufio.ErrBufferFull {
		return nil, err
	}

	// Slow path: line is longer than bufio buffer. Accumulate.
	// line contains the first chunk (without '\n', buffer was full).
	buf := make([]byte, 0, len(line)*2)
	buf = append(buf, line...)
	for {
		chunk, err := r.br.ReadSlice('\n')
		if err == nil {
			buf = append(buf, chunk...) // includes '\n'
			break
		}
		if err != bufio.ErrBufferFull {
			return nil, err
		}
		buf = append(buf, chunk...)
	}
	// buf includes '\n', check preceding '\r'
	if len(buf) < 2 || buf[len(buf)-2] != '\r' {
		return nil, fmt.Errorf("protocol: malformed line")
	}
	return buf[:len(buf)-2], nil
}

func parseInt(b []byte) (int64, error) {
	if len(b) == 0 {
		return 0, fmt.Errorf("protocol: empty integer")
	}
	neg := false
	if b[0] == '-' {
		neg = true
		b = b[1:]
		if len(b) == 0 {
			return 0, fmt.Errorf("protocol: lone minus")
		}
	}
	var n int64
	for _, c := range b {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("protocol: invalid digit %q", c)
		}
		// overflow check
		if n > (math.MaxInt64-int64(c-'0'))/10 {
			return 0, fmt.Errorf("protocol: integer overflow")
		}
		n = n*10 + int64(c-'0')
	}
	if neg {
		n = -n
	}
	return n, nil
}

// readInt reads a line and parses it as int64 (for :<n>\r\n and $<n>\r\n etc).
func (r *Reader) readInt() (int64, error) {
	line, err := r.readLine()
	if err != nil {
		return 0, wrapErr(err)
	}
	return parseInt(line)
}

// expectCRLF reads exactly 2 bytes and verifies they are \r\n.
func (r *Reader) expectCRLF() error {
	b1, err := r.br.ReadByte()
	if err != nil {
		return err
	}
	b2, err := r.br.ReadByte()
	if err != nil {
		return err
	}
	if b1 != '\r' || b2 != '\n' {
		return fmt.Errorf("protocol: expected CRLF, got %q%q", b1, b2)
	}
	return nil
}

func (r *Reader) readSimpleString() (Value, error) {
	line, err := r.readLine()
	if err != nil {
		return nil, wrapErr(err)
	}
	return SimpleString(string(line)), nil
}

func (r *Reader) readError() (Value, error) {
	line, err := r.readLine()
	if err != nil {
		return nil, err
	}
	return Error(string(line)), nil
}

func (r *Reader) readInteger() (Value, error) {
	n, err := r.readInt()
	if err != nil {
		return nil, err
	}
	return Integer(n), nil
}

func (r *Reader) readBulkString() (Value, error) {
	n, err := r.readInt() // parse "$<n>\r\n"
	if err != nil {
		return nil, err
	}
	if n > maxBulkLen {
		return nil, fmt.Errorf("protocol: bulk string is too long (%d)", n)
	}
	if n == -1 {
		return BulkString(nil), nil
	}
	if n < -1 {
		return nil, fmt.Errorf("protocol: unsupported bulk string len (%d)", n)
	}

	buf := make([]byte, n)
	if _, err := io.ReadFull(r.br, buf); err != nil {
		return nil, err
	}
	// read trailing \r\n and validate
	if err := r.expectCRLF(); err != nil {
		return nil, err
	}
	return BulkString(buf), nil
}

func (r *Reader) readArray() (Value, error) {
	n, err := r.readInt() // parse "*<n>\r\n"
	if err != nil {
		return nil, err
	}
	if n > maxArrayLen {
		return nil, fmt.Errorf("protocol: array size is too big (%d)", n)
	}
	if n == -1 {
		return Array(nil), nil
	}
	if n < -1 {
		return nil, fmt.Errorf("protocol: unsupported array len (%d)", n)
	}
	var values []Value
	if n > 0 {
		values = make([]Value, n)
		for i := range n {
			value, err := r.ReadValue()
			if err != nil {
				return nil, err
			}
			values[i] = value
		}
	}
	return Array(values), nil
}

func wrapErr(e error) error {
	if errors.Is(e, io.EOF) {
		return io.ErrUnexpectedEOF
	}
	return e
}
