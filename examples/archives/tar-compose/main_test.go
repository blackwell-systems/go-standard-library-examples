package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"strings"
	"testing"
)

func pack(t *testing.T, extra string) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := compose(&b, "oak"); err != nil {
		t.Fatal(err)
	}
	g, err := gzip.NewReader(&b)
	if err != nil {
		t.Fatal(err)
	}
	p, err := io.ReadAll(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 2048 {
		t.Fatal(len(p))
	}
	p, err = repack(p, []byte(extra))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLimitBoundary(t *testing.T) {
	zeros := strings.Repeat("\x00", 10)
	for _, tc := range []struct {
		extra string
		limit int64
		want  error
	}{
		{"", 2048, nil}, {"", 2047, errTooLong}, {"", 600, errTooLong}, {"", 0, errTooLong},
		{zeros, 2058, nil}, {zeros, 2057, errTooLong},
		{"\x00\x00x", 4096, errTrailing},
	} {
		_, err := report(bytes.NewReader(pack(t, tc.extra)), tc.limit)
		if !errors.Is(err, tc.want) {
			t.Fatalf("%q %d: %v", tc.extra, tc.limit, err)
		}
	}
}

// TAR traversal alone does not reach the checksum of the gzip member.
func TestIndependentCompletion(t *testing.T) {
	p := pack(t, "tail")
	p[len(p)-8] ^= 1
	g, err := gzip.NewReader(bytes.NewReader(p))
	if err != nil {
		t.Fatal(err)
	}
	r := tar.NewReader(g)
	if _, err := r.Next(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Next(); err != io.EOF {
		t.Fatal(err)
	}
	body, err := io.ReadAll(g)
	if string(body) != "tail" || !errors.Is(err, gzip.ErrChecksum) {
		t.Fatal(string(body), err)
	}
	if err := g.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestTruncatedMember(t *testing.T) {
	p := pack(t, "")
	for n := range p {
		if _, err := report(bytes.NewReader(p[:n]), 4096); err == nil {
			t.Fatal("accepted prefix", n)
		}
	}
}

type failingSink struct{}

func (failingSink) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestSinkError(t *testing.T) {
	if err := compose(failingSink{}, "oak"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

// The gzip reader joins the members of a stream.
func TestSecondMember(t *testing.T) {
	for content, want := range map[string]error{"": nil, "\x00\x00": nil, "more": errTrailing} {
		var b bytes.Buffer
		if err := compose(&b, "oak"); err != nil {
			t.Fatal(err)
		}
		g := gzip.NewWriter(&b)
		if _, err := io.WriteString(g, content); err != nil {
			t.Fatal(err)
		}
		if err := g.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := report(&b, 4096); !errors.Is(err, want) {
			t.Fatalf("%q: %v", content, err)
		}
	}
}
