package main

import (
	"errors"
	"io"
	"testing"
)

type partialReader struct {
	done bool
	err  error
}

func (r *partialReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, r.err
	}
	r.done = true
	return copy(p, "AB"), r.err
}

func TestReadAllPartial(t *testing.T) {
	failure := errors.New("read failure")
	for _, tc := range []struct {
		source error
		want   error
	}{
		{io.EOF, nil},
		{failure, failure},
	} {
		data, err := io.ReadAll(&partialReader{err: tc.source})
		if string(data) != "AB" || err != tc.want {
			t.Fatalf("got %q, %v; want AB, %v", data, err, tc.want)
		}
	}
}
