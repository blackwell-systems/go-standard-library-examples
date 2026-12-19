package main

import (
	"bytes"
	"errors"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"testing/iotest"
)

func TestReportSources(t *testing.T) {
	const input = "Go library"
	const want = "bytes: 10\n"
	f, err := os.CreateTemp(t.TempDir(), "input")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(input); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	for name, src := range map[string]io.Reader{
		"string": strings.NewReader(input),
		"buffer": bytes.NewBufferString(input),
		"file":   f,
		"short":  iotest.OneByteReader(strings.NewReader(input)),
	} {
		t.Run(name, func(t *testing.T) {
			var dst bytes.Buffer
			if err := report(&dst, src); err != nil {
				t.Fatal(err)
			}
			if dst.String() != want {
				t.Fatalf("got %q, want %q", dst.String(), want)
			}
		})
	}
}

func TestReportConnection(t *testing.T) {
	r, w := net.Pipe()
	defer r.Close()
	defer w.Close()
	done := make(chan error, 1)
	go func() {
		_, err := io.WriteString(w, "Go library")
		done <- errors.Join(err, w.Close())
	}()
	var dst bytes.Buffer
	err := report(&dst, r)
	_ = r.Close()
	if err := errors.Join(err, <-done); err != nil {
		t.Fatal(err)
	}
	if dst.String() != "bytes: 10\n" {
		t.Fatalf("got %q", dst.String())
	}
}

type errorWriter struct{ err error }

func (w errorWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestReportErrors(t *testing.T) {
	failure := errors.New("stream failure")
	var dst bytes.Buffer
	if err := report(&dst, iotest.ErrReader(failure)); !errors.Is(err, failure) {
		t.Fatalf("got %v", err)
	}
	if dst.Len() != 0 {
		t.Fatal("reported a count after a failed transfer")
	}
	if err := report(errorWriter{failure}, strings.NewReader("data")); !errors.Is(err, failure) {
		t.Fatalf("got %v", err)
	}
}
