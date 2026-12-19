package main

import (
	"bytes"
	"errors"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

type countedReader struct {
	*strings.Reader
	count int
}

func (r *countedReader) ReadRune() (rune, int, error) {
	ch, n, err := r.Reader.ReadRune()
	r.count += n
	return ch, n, err
}

func TestReaderBoundaries(t *testing.T) {
	r := &countedReader{Reader: strings.NewReader("aXYZ")}
	span := regexp.MustCompile("a").FindReaderIndex(r)
	if !slices.Equal(span, []int{0, 1}) || r.count < span[1] {
		t.Fatalf("span %v, consumed %d", span, r.count)
	}
	// Pinned lookahead observation, not a fixed consumption contract.
	if r.count <= span[1] {
		t.Fatalf("pinned lookahead changed: %d", r.count)
	}
	if !regexp.MustCompile("é").MatchReader(strings.NewReader("é")) {
		t.Fatal("rune reader matching")
	}
	got := regexp.MustCompile("(é)").FindReaderSubmatchIndex(strings.NewReader("aé"))
	if !slices.Equal(got, []int{1, 3, 1, 3}) {
		t.Fatal(got)
	}
}

type failedWriter struct{ err error }

func (w failedWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestFramingFailures(t *testing.T) {
	var out bytes.Buffer
	if err := writeIDs(&out, strings.NewReader("id=12\ninvalid\n")); err == nil {
		t.Fatal("invalid record accepted")
	}
	if out.String() != "12\n" {
		t.Fatalf("partial progress: %q", out.String())
	}
	cause := errors.New("input failed")
	if err := writeIDs(&out, iotest.ErrReader(cause)); !errors.Is(err, cause) {
		t.Fatalf("input error: %v", err)
	}
	cause = errors.New("output failed")
	if err := writeIDs(failedWriter{cause}, strings.NewReader("id=12\n")); !errors.Is(err, cause) {
		t.Fatalf("output error: %v", err)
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
