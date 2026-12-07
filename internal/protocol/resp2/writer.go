package resp2

import "io"

type Writer struct {
	w io.Writer
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w}
}

func (w *Writer) WriteValue(v Value) error {
	_, err := v.WriteTo(w.w)
	return err
}
