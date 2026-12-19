package main

import (
	"bufio"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/lzw"
	"compress/zlib"
	"errors"
	"io"
	"os"
	"testing"
)

func deliver(dst io.Writer, input []byte) error {
	outer := bufio.NewWriter(dst)
	w := gzip.NewWriter(outer)
	_, err := w.Write(input)
	if err == nil {
		err = w.Flush()
	}
	if err := errors.Join(err, w.Close()); err != nil {
		return err
	}
	return outer.Flush()
}

var sinkErr = errors.New("sink failed")

type switchSink struct {
	bytes.Buffer
	fail   bool
	closed bool
}

func (s *switchSink) Write(p []byte) (int, error) {
	if s.fail {
		return 0, sinkErr
	}
	return s.Buffer.Write(p)
}

func (s *switchSink) Close() error { s.closed = true; return nil }

func TestFlushIsNotCompletion(t *testing.T) {
	var dst bytes.Buffer
	w := gzip.NewWriter(&dst)
	if _, err := w.Write([]byte("cedar")); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(bytes.NewReader(dst.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	if string(got) != "cedar" || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(string(got), err)
	}
	_ = r.Close()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r, err = gzip.NewReader(&dst)
	if err != nil {
		t.Fatal(err)
	}
	got, err = io.ReadAll(r)
	if err != nil || string(got) != "cedar" {
		t.Fatal(string(got), err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestHeaderAndFinalizationFailures(t *testing.T) {
	s := &switchSink{fail: true}
	w := gzip.NewWriter(s)
	if _, err := w.Write([]byte("cedar")); !errors.Is(err, sinkErr) {
		t.Fatal(err)
	}
	s = &switchSink{}
	w.Reset(s)
	if _, err := w.Write([]byte("cedar")); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	s.fail = true
	if err := w.Close(); !errors.Is(err, sinkErr) {
		t.Fatal(err)
	}
}

func TestBodyFlushFailure(t *testing.T) {
	s := &switchSink{}
	w := gzip.NewWriter(s)
	if _, err := w.Write([]byte("cedar")); err != nil {
		t.Fatal(err)
	}
	s.fail = true
	if err := w.Flush(); !errors.Is(err, sinkErr) {
		t.Fatal(err)
	}
	if err := w.Close(); !errors.Is(err, sinkErr) {
		t.Fatal(err)
	}
}

type limitedSink struct {
	bytes.Buffer
	limit int
}

func (s *limitedSink) Write(p []byte) (int, error) {
	remaining := s.limit - s.Len()
	if remaining < len(p) {
		n, _ := s.Buffer.Write(p[:remaining])
		return n, sinkErr
	}
	return s.Buffer.Write(p)
}

func TestTrailerFailure(t *testing.T) {
	var good bytes.Buffer
	if err := deliver(&good, []byte("cedar")); err != nil {
		t.Fatal(err)
	}
	// Locate the trailer from a successful member in this execution.
	// No compressed-byte or compressed-length golden is retained.
	s := &limitedSink{limit: good.Len() - 8}
	w := gzip.NewWriter(s)
	if _, err := w.Write([]byte("cedar")); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); !errors.Is(err, sinkErr) || s.Len() != s.limit || !bytes.Equal(s.Bytes(), good.Bytes()[:s.limit]) {
		t.Fatal(err, s.Len(), s.limit)
	}
}

func TestDeliver(t *testing.T) {
	s := &switchSink{}
	if err := deliver(s, []byte("cedar")); err != nil || s.closed {
		t.Fatal(err, s.closed)
	}
	r, err := gzip.NewReader(s)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	if err != nil || string(got) != "cedar" {
		t.Fatal(string(got), err)
	}
	if err := r.Close(); err != nil || s.closed {
		t.Fatal(err, s.closed)
	}
}

func TestOuterFlushAndOwnership(t *testing.T) {
	s := &switchSink{}
	outer := bufio.NewWriter(s)
	w := gzip.NewWriter(outer)
	if _, err := w.Write([]byte("cedar")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil || s.Len() != 0 || s.closed {
		t.Fatal(err, s.Len(), s.closed)
	}
	s.fail = true
	if err := outer.Flush(); !errors.Is(err, sinkErr) || s.closed {
		t.Fatal(err, s.closed)
	}
	if err := deliver(&switchSink{fail: true}, []byte("cedar")); !errors.Is(err, sinkErr) {
		t.Fatal(err)
	}
}

func newCodec(t *testing.T, name string, dst io.Writer) io.WriteCloser {
	t.Helper()
	switch name {
	case "gzip":
		return gzip.NewWriter(dst)
	case "flate":
		w, err := flate.NewWriter(dst, flate.DefaultCompression)
		if err != nil {
			t.Fatal(err)
		}
		return w
	case "zlib":
		return zlib.NewWriter(dst)
	case "lzw":
		return lzw.NewWriter(dst, lzw.LSB, 8)
	default:
		t.Fatal("unknown codec", name)
		return nil
	}
}

func TestWriterLifecycle(t *testing.T) {
	for _, name := range []string{"gzip", "flate", "zlib", "lzw"} {
		t.Run(name, func(t *testing.T) {
			s := &switchSink{}
			w := newCodec(t, name, s)
			if _, err := w.Write([]byte("cedar")); err != nil {
				t.Fatal(err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			before := bytes.Clone(s.Bytes())
			if n, err := w.Write([]byte("x")); n != 0 || err == nil || !bytes.Equal(before, s.Bytes()) || s.closed {
				t.Fatal(n, err, s.closed)
			}
			s = &switchSink{}
			w = newCodec(t, name, s)
			if _, err := w.Write([]byte("cedar")); err != nil {
				t.Fatal(err)
			}
			s.fail = true
			if err := w.Close(); !errors.Is(err, sinkErr) {
				t.Fatal(err)
			}
			// A repeated Close after success reports no error in any package,
			// but zlib appends another trailer in Go 1.27.4.
			ok := &switchSink{}
			again := newCodec(t, name, ok)
			if err := again.Close(); err != nil {
				t.Fatal(err)
			}
			size := ok.Len()
			if err := again.Close(); err != nil {
				t.Fatal(err)
			}
			if extra := ok.Len() - size; name == "zlib" && extra != 4 || name != "zlib" && extra != 0 {
				t.Fatal(name, extra)
			}
			// Package-specific repeat-Close behavior, not a shared contract.
			err := w.Close()
			if name == "lzw" && err != nil || name != "lzw" && !errors.Is(err, sinkErr) {
				t.Fatal(err)
			}
		})
	}
}

func TestOutput(t *testing.T) {
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q, want %q", b.Bytes(), want)
	}
}
