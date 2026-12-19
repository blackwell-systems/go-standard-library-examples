package main

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

var terminal = errors.New("terminal read error")

type partial struct{ done bool }

func (r *partial) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	r.done = true
	return copy(p, []byte("abc")), terminal
}
func TestBoundaries(t *testing.T) {
	key := []byte("fixture")
	for _, x := range []struct {
		p     string
		limit int64
		err   error
	}{{"", 0, nil}, {"abc", 3, nil}, {"abc", 2, errSize}, {"", -1, errSize}, {"", 1<<20 + 1, errSize}} {
		out, e := admit(bytes.NewBufferString(x.p), key, tagFor(key, []byte(x.p)), x.limit)
		if !errors.Is(e, x.err) || e != nil && out != nil || e == nil && string(out) != x.p {
			t.Fatalf("case %q/%d: %v", x.p, x.limit, e)
		}
	}
}
func TestTerminalErrorEvenWithCorrectTag(t *testing.T) {
	key := []byte("fixture")
	out, e := admit(&partial{}, key, tagFor(key, []byte("abc")), 3)
	if !errors.Is(e, terminal) || out != nil {
		t.Fatal("authenticated prefix is not complete input")
	}
}
func TestTagAndKeyRejection(t *testing.T) {
	key := []byte("fixture")
	p := []byte("abc")
	tag := tagFor(key, p)
	for _, x := range []struct{ k, p, tag []byte }{{[]byte("wrong"), p, tag}, {key, []byte("abd"), tag}, {key, p, tag[:len(tag)-1]}} {
		out, e := admit(bytes.NewReader(x.p), x.k, x.tag, 3)
		if !errors.Is(e, errMAC) || out != nil {
			t.Fatal("must reject without publishing")
		}
	}
}
func TestAuthenticationIsNotReplayPolicy(t *testing.T) {
	key := []byte("fixture")
	p := []byte("abc")
	tag := tagFor(key, p)
	for range 2 {
		out, e := admit(bytes.NewReader(p), key, tag, 3)
		if e != nil || !bytes.Equal(out, p) {
			t.Fatal("same authentic message admitted again")
		}
	}
}
