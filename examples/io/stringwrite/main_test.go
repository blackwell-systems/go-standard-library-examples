package main

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type counted struct {
	bytes.Buffer
	writes, strings int
}

func (w *counted) Write(p []byte) (int, error) {
	w.writes++
	return w.Buffer.Write(p)
}

func (w *counted) WriteString(s string) (int, error) {
	w.strings++
	return w.Buffer.WriteString(s)
}

func TestWriteStringDispatch(t *testing.T) {
	var w counted
	var b io.ByteWriter = &w
	if err := b.WriteByte('A'); err != nil {
		t.Fatal(err)
	}
	for _, dst := range []io.Writer{&w, writerOnly{&w}} {
		if n, err := io.WriteString(dst, "\u00e9"); n != 2 || err != nil {
			t.Fatalf("write: %d %v", n, err)
		}
	}
	if w.writes != 1 || w.strings != 1 || w.String() != "A\u00e9\u00e9" {
		t.Fatalf("got %d %d %q", w.writes, w.strings, w.String())
	}
}

type failing struct {
	calls int
	err   error
}

func (w *failing) Write([]byte) (int, error) {
	w.calls++
	return 1, w.err
}

func TestWriteStringPartial(t *testing.T) {
	failure := errors.New("write failure")
	w := &failing{err: failure}
	if n, err := io.WriteString(w, "AB"); n != 1 || err != failure || w.calls != 1 {
		t.Fatalf("got %d %v calls=%d", n, err, w.calls)
	}
}
