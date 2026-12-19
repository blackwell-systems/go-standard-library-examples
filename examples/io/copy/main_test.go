package main

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

type chunkWriter struct {
	bytes.Buffer
	sizes []int
}

func (w *chunkWriter) Write(p []byte) (int, error) {
	w.sizes = append(w.sizes, len(p))
	return w.Buffer.Write(p)
}

func TestCopyBufferStages(t *testing.T) {
	w := new(chunkWriter)
	src := readerOnly{strings.NewReader("ABCDEFGH")}
	n, err := io.CopyBuffer(writerOnly{w}, src, make([]byte, 3))
	if n != 8 || err != nil || w.String() != "ABCDEFGH" {
		t.Fatalf("got %d %q %v", n, w.String(), err)
	}
	if !reflect.DeepEqual(w.sizes, []int{3, 3, 2}) {
		t.Fatalf("write sizes = %v", w.sizes)
	}
}

func TestCopyBufferNil(t *testing.T) {
	var dst bytes.Buffer
	n, err := io.CopyBuffer(writerOnly{&dst},
		readerOnly{strings.NewReader("AB")}, nil)
	if n != 2 || err != nil || dst.String() != "AB" {
		t.Fatalf("got %d %q %v", n, dst.String(), err)
	}
}

func TestEmptyBufferPanicsBeforeDispatch(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for non-nil empty buffer")
		}
	}()
	_, _ = io.CopyBuffer(io.Discard, strings.NewReader("AB"),
		make([]byte, 0, 8))
}

type finalReader struct {
	data string
	err  error
}

func (r *finalReader) Read(p []byte) (int, error) {
	n := copy(p, r.data)
	r.data = r.data[n:]
	if len(r.data) == 0 {
		return n, r.err
	}
	return n, nil
}

type failingWriter struct {
	n   int
	err error
}

func (w failingWriter) Write([]byte) (int, error) {
	return w.n, w.err
}

func TestCopyErrors(t *testing.T) {
	readErr := errors.New("read failure")
	writeErr := errors.New("write failure")
	var dst bytes.Buffer
	n, err := io.Copy(writerOnly{&dst}, &finalReader{"AB", readErr})
	if n != 2 || err != readErr || dst.String() != "AB" {
		t.Fatalf("read failure: %d %q %v", n, dst.String(), err)
	}
	n, err = io.Copy(failingWriter{1, nil},
		readerOnly{strings.NewReader("AB")})
	if n != 1 || err != io.ErrShortWrite {
		t.Fatalf("short write: %d %v", n, err)
	}
	n, err = io.Copy(failingWriter{1, writeErr},
		&finalReader{"AB", readErr})
	if n != 1 || err != writeErr {
		t.Fatalf("write failure: %d %v", n, err)
	}
}

func TestCopyNBoundaries(t *testing.T) {
	for _, tc := range []struct {
		size int64
		want int64
		left int
		err  error
	}{
		{0, 0, 4, nil},
		{2, 2, 2, nil},
		{4, 4, 0, nil},
		{5, 4, 0, io.EOF},
	} {
		src := strings.NewReader("ABCD")
		var dst bytes.Buffer
		n, err := io.CopyN(&dst, src, tc.size)
		if n != tc.want || err != tc.err || src.Len() != tc.left {
			t.Errorf("size %d: %d %v left=%d", tc.size, n, err, src.Len())
		}
	}
}

func TestCopyNCompletedCount(t *testing.T) {
	failure := errors.New("write failure")
	n, err := io.CopyN(failingWriter{2, failure},
		strings.NewReader("AB"), 2)
	if n != 2 || err != nil {
		t.Fatalf("got %d %v", n, err)
	}
}
