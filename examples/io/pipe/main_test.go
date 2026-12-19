package main

import (
	"errors"
	"io"
	"testing"
)

type result struct {
	n   int
	err error
}

func TestPipeTransfer(t *testing.T) {
	r, w := io.Pipe()
	t.Cleanup(func() { r.Close(); w.Close() })
	done := make(chan result, 1)
	go func() {
		n, err := w.Write([]byte("ABCD"))
		w.CloseWithError(err)
		done <- result{n, err}
	}()
	p := make([]byte, 2)
	for _, want := range []string{"AB", "CD"} {
		n, err := r.Read(p)
		if n != 2 || err != nil || string(p[:n]) != want {
			t.Fatalf("read: %d %q %v", n, p[:n], err)
		}
		if want == "AB" {
			select {
			case got := <-done:
				t.Fatalf("write completed early: %+v", got)
			default:
			}
		}
	}
	if n, err := r.Read(p); n != 0 || err != io.EOF {
		t.Fatalf("end: %d %v", n, err)
	}
	if got := <-done; got.n != 4 || got.err != nil {
		t.Fatalf("write: %+v", got)
	}
}

func TestWriterCloseError(t *testing.T) {
	r, w := io.Pipe()
	defer r.Close()
	failure := errors.New("producer failure")
	if err := w.CloseWithError(failure); err != nil {
		t.Fatal(err)
	}
	if err := w.CloseWithError(errors.New("later")); err != nil {
		t.Fatal(err)
	}
	if n, err := r.Read(make([]byte, 1)); n != 0 || err != failure {
		t.Fatalf("read: %d %v", n, err)
	}
	if n, err := w.Write([]byte("A")); n != 0 || err != io.ErrClosedPipe {
		t.Fatalf("closed writer: %d %v", n, err)
	}
}

func TestReaderCloseDuringWrite(t *testing.T) {
	for _, failure := range []error{nil, errors.New("consumer failure")} {
		r, w := io.Pipe()
		t.Cleanup(func() { r.Close(); w.Close() })
		done := make(chan result, 1)
		go func() {
			n, err := w.Write([]byte("ABCD"))
			done <- result{n, err}
		}()
		p := make([]byte, 2)
		if n, err := r.Read(p); n != 2 || err != nil || string(p) != "AB" {
			t.Fatalf("read: %d %q %v", n, p, err)
		}
		var err error
		if failure == nil {
			err = r.Close()
		} else {
			err = r.CloseWithError(failure)
		}
		if err != nil {
			t.Fatal(err)
		}
		want := failure
		if want == nil {
			want = io.ErrClosedPipe
		}
		if got := <-done; got.n != 2 || got.err != want {
			t.Fatalf("write: %+v, want 2 %v", got, want)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWriterClose(t *testing.T) {
	r, w := io.Pipe()
	defer r.Close()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if n, err := r.Read(make([]byte, 1)); n != 0 || err != io.EOF {
		t.Fatalf("read: %d %v", n, err)
	}
}
