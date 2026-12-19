package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"testing"
)

type failedWriter struct{ err error }

func (w failedWriter) Write([]byte) (int, error) { return 0, w.err }

func TestFlushFailureAndReset(t *testing.T) {
	failure := errors.New("destination failed")
	for _, tc := range []struct {
		dst     io.Writer
		want    error
		pending int
	}{
		{&partialWriter{}, io.ErrShortWrite, 4},
		{failedWriter{failure}, failure, 6},
	} {
		w := bufio.NewWriterSize(tc.dst, 8)
		if n, err := w.Write([]byte("record")); n != 6 || err != nil {
			t.Fatal(n, err)
		}
		if err := w.Flush(); err != tc.want || w.Buffered() != tc.pending {
			t.Fatal(err, w.Buffered())
		}
		if n, err := w.WriteString("next"); n != 0 || err != tc.want {
			t.Fatal(n, err)
		}
		if err := w.WriteByte('x'); err != tc.want {
			t.Fatal(err)
		}
		if n, err := w.WriteRune('é'); n != 0 || err != tc.want {
			t.Fatal(n, err)
		}
		if err := w.Flush(); err != tc.want {
			t.Fatal(err)
		}
		var next bytes.Buffer
		w.Reset(&next)
		if w.Buffered() != 0 || w.Available() != w.Size() || w.Flush() != nil {
			t.Fatal("reset retained failed state")
		}
		if n, err := w.WriteString("new"); n != 3 || err != nil {
			t.Fatal(n, err)
		}
		if err := w.Flush(); err != nil || next.String() != "new" {
			t.Fatal(err, next.String())
		}
	}
}

func TestImplicitFlush(t *testing.T) {
	var dst bytes.Buffer
	w := bufio.NewWriterSize(&dst, 4)
	if n, err := w.Write([]byte("abcd")); n != 4 || err != nil {
		t.Fatal(n, err)
	}
	if dst.Len() != 0 || w.Buffered() != 4 || w.Available() != 0 {
		t.Fatal("exact fit did not remain buffered")
	}
	if err := w.WriteByte('e'); err != nil || dst.String() != "abcd" || w.Buffered() != 1 {
		t.Fatal(err, dst.String(), w.Buffered())
	}
	if err := w.Flush(); err != nil || dst.String() != "abcde" {
		t.Fatal(err, dst.String())
	}
}

func TestPrimitives(t *testing.T) {
	var dst bytes.Buffer
	var w bufio.Writer
	w.Reset(&dst)
	if w.Size() <= 0 || bufio.NewWriterSize(&w, w.Size()) != &w {
		t.Fatal("writer not initialized or reused")
	}
	if err := w.WriteByte('a'); err != nil {
		t.Fatal(err)
	}
	if n, err := w.WriteRune('é'); n != 2 || err != nil {
		t.Fatal(n, err)
	}
	p := append(w.AvailableBuffer(), 'b')
	if w.Buffered() != 3 {
		t.Fatal("append committed bytes")
	}
	if n, err := w.Write(p); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	w.Reset(&w)
	if err := w.Flush(); err != nil || dst.String() != "aéb" {
		t.Fatal(err, dst.String())
	}
}
