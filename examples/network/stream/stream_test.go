package stream

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"testing"
	"time"
)

var errSize = errors.New("frame exceeds limit")

// tag::read-frame[]
func readFrame(r io.Reader, max uint16) ([]byte, error) {
	var header [2]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint16(header[:])
	if n > max {
		return nil, errSize
	}
	p := make([]byte, n)
	if _, err := io.ReadFull(r, p); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	return p, nil
}

// end::read-frame[]

func pipe(t *testing.T) (net.Conn, net.Conn) {
	t.Helper()
	a, b := net.Pipe()
	t.Cleanup(func() { a.Close(); b.Close() })
	for _, c := range []net.Conn{a, b} {
		if err := c.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	return a, b
}

func TestFrameBoundaries(t *testing.T) {
	a, b := pipe(t)
	done := make(chan error, 1)
	go func() {
		defer b.Close()
		for _, p := range [][]byte{{0}, {3, 'o'}, {'a', 'k', 0, 0, 0, 1, 'x'}} {
			n, err := b.Write(p)
			if err != nil {
				done <- err
				return
			}
			if n != len(p) {
				done <- io.ErrShortWrite
				return
			}
		}
		done <- nil
	}()
	for _, want := range []string{"oak", "", "x"} {
		got, err := readFrame(a, 3)
		if err != nil || string(got) != want {
			t.Fatalf("frame %q: %v", got, err)
		}
	}
	if got, err := readFrame(a, 3); got != nil || err != io.EOF {
		t.Fatal(got, err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
func TestFrameFailures(t *testing.T) {
	for _, tc := range []struct {
		wire      []byte
		want      error
		remaining int
	}{
		{[]byte{0}, io.ErrUnexpectedEOF, 0},
		{[]byte{0, 3}, io.ErrUnexpectedEOF, 0},
		{[]byte{0, 3, 'x'}, io.ErrUnexpectedEOF, 0},
		{[]byte{0, 4, 'a', 'b', 'c', 'd'}, errSize, 4},
	} {
		r := bytes.NewReader(tc.wire)
		got, err := readFrame(r, 3)
		if got != nil || !errors.Is(err, tc.want) || r.Len() != tc.remaining {
			t.Fatal(got, err, r.Len())
		}
	}
}
func TestDeadlineRecovery(t *testing.T) {
	a, b := pipe(t)
	expired := time.Now().Add(-time.Second)
	if err := a.SetReadDeadline(expired); err != nil {
		t.Fatal(err)
	}
	var p [1]byte
	if n, err := a.Read(p[:]); n != 0 || !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal(n, err)
	}
	if err := a.SetReadDeadline(time.Time{}); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := b.Write([]byte{'x'})
		if err != nil {
			b.Close()
		}
		done <- err
	}()
	if n, err := a.Read(p[:]); n != 1 || err != nil || p[0] != 'x' {
		t.Fatal(n, err, p)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
func TestPeerCloseCompletesRead(t *testing.T) {
	a, b := pipe(t)
	started := make(chan struct{})
	done := make(chan error, 1)
	go func() { close(started); var p [1]byte; _, err := a.Read(p[:]); done <- err }()
	<-started
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, io.EOF) {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("reader did not complete")
	}
}

func TestPartialWriteDeadline(t *testing.T) {
	a, b := pipe(t)
	type result struct {
		n   int
		err error
	}
	done := make(chan result, 1)
	go func() { n, err := a.Write([]byte("oak")); done <- result{n, err} }()
	var p [1]byte
	if _, err := io.ReadFull(b, p[:]); err != nil || p[0] != 'o' {
		t.Fatal(p, err)
	}
	if err := a.SetWriteDeadline(time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-done:
		if r.n != 1 || !errors.Is(r.err, os.ErrDeadlineExceeded) {
			t.Fatal(r)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("writer did not complete")
	}
}

type limitedWriter struct{ accepted []byte }

var errStopped = errors.New("fixture writer stopped")

func (w *limitedWriter) Write(p []byte) (int, error) {
	n := len(p)
	if n > 2 {
		n = 2
	}
	w.accepted = append(w.accepted, p[:n]...)
	if n < len(p) {
		return n, errStopped
	}
	return n, nil
}
func TestBuffersConsumePrefix(t *testing.T) {
	original := net.Buffers{[]byte("oak"), []byte("leaf")}
	pending := append(net.Buffers(nil), original...)
	w := new(limitedWriter)
	n, err := pending.WriteTo(w)
	if n != 2 || !errors.Is(err, errStopped) || string(w.accepted) != "oa" || len(pending) != 2 || string(pending[0]) != "k" || string(pending[1]) != "leaf" {
		t.Fatal(n, err, pending)
	}
	if len(original) != 2 || string(original[0]) != "oak" || string(original[1]) != "leaf" {
		t.Fatal(original)
	}
	var dst bytes.Buffer
	n, err = pending.WriteTo(&dst)
	if n != 5 || err != nil || dst.String() != "kleaf" || len(pending) != 0 {
		t.Fatal(n, err, dst.String(), pending)
	}
}

// A completed frame is not a proof of a completed stream.
type terminalBody struct{ done bool }

func (r *terminalBody) Read(p []byte) (int, error) {
	if r.done {
		return 0, errStopped
	}
	r.done = true
	return copy(p, "oak"), errStopped
}
func TestCompleteFrameVersusStream(t *testing.T) {
	r := io.MultiReader(bytes.NewReader([]byte{0, 3}), new(terminalBody))
	got, err := readFrame(r, 3)
	if err != nil || string(got) != "oak" {
		t.Fatal(got, err)
	}
	if got, err := readFrame(r, 3); got != nil || !errors.Is(err, errStopped) {
		t.Fatal(got, err)
	}
}
