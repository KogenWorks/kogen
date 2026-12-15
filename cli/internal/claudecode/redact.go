package claudecode

import (
	"bytes"
	"io"
)

type redactWriter struct {
	w            io.Writer
	secret, mark []byte
	pending      []byte
}

func newRedactWriter(w io.Writer, secret, mark string) *redactWriter {
	return &redactWriter{w: w, secret: []byte(secret), mark: []byte(mark)}
}

func (r *redactWriter) Write(p []byte) (int, error) {
	if len(r.secret) == 0 {
		return r.w.Write(p)
	}
	buf := append(r.pending, p...)
	var out []byte
	for len(buf) >= len(r.secret) {
		if bytes.HasPrefix(buf, r.secret) {
			out = append(out, r.mark...)
			buf = buf[len(r.secret):]
		} else {
			out = append(out, buf[0])
			buf = buf[1:]
		}
	}
	r.pending = append([]byte{}, buf...)
	if _, err := r.w.Write(out); err != nil {
		return 0, err
	}
	return len(p), nil
}

// copyRedacted copies r to w and then keeps draining r, even after a write error, so the writer
// of the pipe never blocks.
func copyRedacted(w io.Writer, r io.Reader, failed chan<- struct{}) {
	if _, err := io.Copy(w, r); err != nil {
		failed <- struct{}{}
	}
	io.Copy(io.Discard, r)
}

// Flush writes the held-back tail.
func (r *redactWriter) Flush() error {
	out := r.pending
	r.pending = nil
	_, err := r.w.Write(out)
	return err
}
