package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestBoundAndCommit(t *testing.T) {
	for _, tc := range []struct {
		text  string
		limit int64
	}{
		{"123", 2}, {"1 2", 3}, {"[", 1}, {"1", -1},
		{"1", 1<<20 + 1}, {"null", 4}, {" null ", 8}, {"", 4},
	} {
		v := 9
		if err := decodeBounded(strings.NewReader(tc.text), &v, tc.limit); err == nil ||
			v != 9 {
			t.Fatal(tc, v, err)
		}
	}
	v := 9
	r := strings.NewReader("123456")
	if err := decodeBounded(r, &v, 2); !errors.Is(err, errLimit) ||
		r.Len() != 3 || v != 9 {
		t.Fatal(r.Len(), v, err)
	}
	if err := decodeBounded(strings.NewReader("42"), &v, 2); err != nil || v != 42 {
		t.Fatal(v, err)
	}
}

func TestNullIsNotAValue(t *testing.T) {
	v := 9
	err := decodeBounded(strings.NewReader("null"), &v, 4)
	if !errors.Is(err, errNull) || v != 9 {
		t.Fatal(v, err)
	}
	err = decodeBounded(strings.NewReader("0"), &v, 4)
	if err != nil || v != 0 {
		t.Fatal(v, err)
	}
}

type badReader struct{}

func (badReader) Read([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestReadFailureDoesNotCommit(t *testing.T) {
	v := 9
	if err := decodeBounded(badReader{}, &v, 8); !errors.Is(err, io.ErrClosedPipe) || v != 9 {
		t.Fatal(v, err)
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
