package resp2

import (
	"fmt"
	"io"
	"strconv"
)

// Value is a single RESP2 value.
type Value interface {
	// WriteTo serializes the value to w in RESP2 wire format.
	WriteTo(w io.Writer) (int64, error)
}

type SimpleStringValue struct {
	s string
}

func (v SimpleStringValue) WriteTo(w io.Writer) (int64, error) {
	n, err := fmt.Fprintf(w, "+%s\r\n", v.s)
	return int64(n), err
}

type ErrorValue struct {
	msg string
}

func (v ErrorValue) Message() string {
	return v.msg
}

func (v ErrorValue) WriteTo(w io.Writer) (int64, error) {
	n, err := fmt.Fprintf(w, "-%s\r\n", v.msg)
	return int64(n), err
}

type IntegerValue struct {
	n int64
}

func (v IntegerValue) WriteTo(w io.Writer) (int64, error) {
	n, err := fmt.Fprintf(w, ":%d\r\n", v.n)
	return int64(n), err
}

type BulkStringValue struct {
	b []byte
}

func (v BulkStringValue) Bytes() []byte {
	return v.b
}

func (v BulkStringValue) WriteTo(w io.Writer) (int64, error) {
	if v.b == nil {
		n, err := w.Write([]byte("$-1\r\n"))
		return int64(n), err
	}
	// One small header + payload + trailer.
	var header [32]byte
	h := append(header[:0], '$')
	h = strconv.AppendInt(h, int64(len(v.b)), 10)
	h = append(h, '\r', '\n')

	var total int64
	for _, part := range [][]byte{h, v.b, {'\r', '\n'}} {
		n, err := w.Write(part)
		total += int64(n)
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

type ArrayValue struct {
	items []Value
}

func (v ArrayValue) Items() []Value {
	return v.items
}

func (v ArrayValue) WriteTo(w io.Writer) (int64, error) {
	var total int64
	n, err := fmt.Fprintf(w, "*%d\r\n", len(v.items))
	total += int64(n)
	if err != nil {
		return total, err
	}
	for _, item := range v.items {
		n, err := item.WriteTo(w)
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

// +s\r\n
func SimpleString(s string) Value {
	return SimpleStringValue{s: s}
}

// -msg\r\n
func Error(msg string) Value {
	return ErrorValue{msg: msg}
}

// :n\r\n
func Integer(n int64) Value {
	return IntegerValue{n: n}
}

// $len\r\n<b>\r\n, b==nil → $-1\r\n
func BulkString(b []byte) Value {
	return BulkStringValue{b: b}
}

// *len\r\n<items>
func Array(items []Value) Value {
	return ArrayValue{items: items}
}
