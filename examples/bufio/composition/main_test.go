package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"strings"
	"testing"
)

type readerOnly struct{ io.Reader }

func TestReaderDispatch(t *testing.T) {
	for _, sourceFast := range []bool{true, false} {
		src := &source{Reader: strings.NewReader("header:payload:tail")}
		var input io.Reader = src
		if !sourceFast {
			input = readerOnly{src}
		}
		r := bufio.NewReaderSize(input, 16)
		if n, err := r.Discard(7); n != 7 || err != nil {
			t.Fatal(n, err)
		}
		var dst destination
		if n, err := io.Copy(&dst, r); n != 12 || err != nil || dst.String() != "payload:tail" {
			t.Fatal(n, err, dst.String())
		}
		if sourceFast && (src.calls != 1 || dst.calls != 0) ||
			!sourceFast && (src.calls != 0 || dst.calls != 1) {
			t.Fatal(src.calls, dst.calls)
		}
	}
}

func TestWriterDelegatesAfterPrefix(t *testing.T) {
	var dst destination
	w := bufio.NewWriterSize(&dst, 4)
	if _, err := w.WriteString("ab"); err != nil {
		t.Fatal(err)
	}
	if n, err := io.Copy(w, readerOnly{strings.NewReader("cdef")}); n != 4 || err != nil {
		t.Fatal(n, err)
	}
	if dst.String() != "abcdef" || dst.calls != 1 || w.Buffered() != 0 {
		t.Fatal(dst.String(), dst.calls, w.Buffered())
	}
}

func TestReadFromFailure(t *testing.T) {
	for _, fast := range []bool{true, false} {
		var dst destination
		var output io.Writer = &dst
		if !fast {
			output = writerOnly{&dst}
		}
		w := bufio.NewWriterSize(output, 8)
		if n, err := w.ReadFrom(&interruptedSource{}); n != 1 || !errors.Is(err, interrupted) {
			t.Fatal(n, err)
		}
		n, err := w.WriteString("y")
		if fast {
			if n != 0 || err != interrupted || w.Flush() != interrupted || dst.String() != "x" {
				t.Fatal(n, err, dst.String())
			}
		} else if n != 1 || err != nil || w.Flush() != nil || dst.String() != "xy" {
			t.Fatal(n, err, dst.String())
		}
	}
}

func TestReadFromTail(t *testing.T) {
	var dst bytes.Buffer
	w := bufio.NewWriterSize(writerOnly{&dst}, 8)
	if n, err := w.ReadFrom(strings.NewReader("abc")); n != 3 || err != nil || w.Buffered() != 3 || dst.Len() != 0 {
		t.Fatal(n, err, w.Buffered(), dst.Len())
	}
	if err := w.Flush(); err != nil || dst.String() != "abc" {
		t.Fatal(err, dst.String())
	}
}

func TestExchange(t *testing.T) {
	p := &peer{reply: *strings.NewReader("ok\n")}
	rw := bufio.NewReadWriter(bufio.NewReader(p), bufio.NewWriter(p))
	if reply, err := exchange(rw); reply != "ok\n" || err != nil {
		t.Fatal(reply, err)
	}
	p = &peer{reply: *strings.NewReader("ok\n")}
	rw = bufio.NewReadWriter(bufio.NewReader(p), bufio.NewWriter(p))
	if _, err := rw.WriteString("status\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := rw.ReadString('\n'); err == nil || p.request.Len() != 0 {
		t.Fatal("read did not preserve unflushed request", err)
	}
}

func TestLayers(t *testing.T) {
	var dst bytes.Buffer
	if err := compressRecord(&dst); err != nil {
		t.Fatal(err)
	}
	z, err := gzip.NewReader(&dst)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(z)
	if err != nil || string(data) != "record" {
		t.Fatal(string(data), err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := compressRecord(failedDestination{}); err != interrupted {
		t.Fatal(err)
	}
}

type failedDestination struct{}

func (failedDestination) Write([]byte) (int, error) { return 0, interrupted }
