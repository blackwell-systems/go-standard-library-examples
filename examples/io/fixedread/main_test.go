package main

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

type dataErrorReader struct {
	data string
	err  error
}

func (r *dataErrorReader) Read(p []byte) (int, error) {
	n := copy(p, r.data)
	r.data = r.data[n:]
	if len(r.data) == 0 {
		return n, r.err
	}
	return n, nil
}

func TestFixedReads(t *testing.T) {
	failure := errors.New("read failure")
	for _, tc := range []struct {
		name string
		r    io.Reader
		size int
		min  int
		want string
		err  error
	}{
		{"empty", strings.NewReader(""), 4, 4, "", io.EOF},
		{"short", strings.NewReader("AB"), 4, 4, "AB", io.ErrUnexpectedEOF},
		{"exact", iotest.OneByteReader(strings.NewReader("ABCD")), 4, 4, "ABCD", nil},
		{"extra", strings.NewReader("ABCDEFGH"), 8, 4, "ABCDEFGH", nil},
		{"small buffer", strings.NewReader("AB"), 1, 2, "", io.ErrShortBuffer},
		{"error before minimum", &dataErrorReader{"AB", failure}, 4, 4, "AB", failure},
		{"error at minimum", &dataErrorReader{"ABCD", failure}, 4, 4, "ABCD", nil},
		{"zero", iotest.ErrReader(failure), 4, 0, "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buf := make([]byte, tc.size)
			n, err := io.ReadAtLeast(tc.r, buf, tc.min)
			if string(buf[:n]) != tc.want || err != tc.err {
				t.Fatalf("got %q, %v; want %q, %v", buf[:n], err, tc.want, tc.err)
			}
		})
	}
}

func TestReadFullLeavesRemainder(t *testing.T) {
	r := strings.NewReader("ABCDEFGH")
	buf := make([]byte, 4)
	n, err := io.ReadFull(r, buf)
	if n != 4 || err != nil || string(buf) != "ABCD" || r.Len() != 4 {
		t.Fatalf("got %q, %d, %v; remaining=%d", buf, n, err, r.Len())
	}
	n, err = io.ReadFull(r, nil)
	if n != 0 || err != nil || r.Len() != 4 {
		t.Fatalf("zero-length read: %d, %v; remaining=%d", n, err, r.Len())
	}
}

func TestShortBufferDoesNotRead(t *testing.T) {
	r := strings.NewReader("ABCD")
	n, err := io.ReadAtLeast(r, make([]byte, 2), 4)
	if n != 0 || err != io.ErrShortBuffer || r.Len() != 4 {
		t.Fatalf("got %d, %v; remaining=%d", n, err, r.Len())
	}
}
