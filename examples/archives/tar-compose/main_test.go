package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"testing"
)

func member(t *testing.T, tail string) []byte {
	t.Helper()
	var b bytes.Buffer
	g := gzip.NewWriter(&b)
	w := tar.NewWriter(g)
	if err := w.WriteHeader(&tar.Header{Name: "report", Size: 3, Mode: 0600}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "oak"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(g, tail); err != nil {
		t.Fatal(err)
	}
	if err := g.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func atTarEOF(t *testing.T, p []byte) *gzip.Reader {
	t.Helper()
	g, err := gzip.NewReader(bytes.NewReader(p))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = g.Close() })
	r := tar.NewReader(g)
	h, err := r.Next()
	if err != nil || h.Name != "report" {
		t.Fatal(h, err)
	}
	body, err := io.ReadAll(r)
	if err != nil || string(body) != "oak" {
		t.Fatal(string(body), err)
	}
	if _, err := r.Next(); err != io.EOF {
		t.Fatal(err)
	}
	return g
}

func TestComplete(t *testing.T) {
	var b bytes.Buffer
	if err := compose(&b, "oak"); err != nil {
		t.Fatal(err)
	}
	if err := finish(atTarEOF(t, b.Bytes()), 0); err != nil {
		t.Fatal(err)
	}
}

func TestIndependentCompletion(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		p := member(t, "tail")
		if corrupt {
			p[len(p)-8] ^= 1
		}
		g := atTarEOF(t, p)
		body, err := io.ReadAll(g)
		if string(body) != "tail" || errors.Is(err, gzip.ErrChecksum) != corrupt || (!corrupt && err != nil) {
			t.Fatal(string(body), err)
		}
		if err := g.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTrailingPolicy(t *testing.T) {
	for _, tc := range []struct {
		cap  int64
		want error
	}{{3, errTrailingLimit}, {4, errTrailingData}, {5, errTrailingData}} {
		err := finish(atTarEOF(t, member(t, "tail")), tc.cap)
		if !errors.Is(err, tc.want) {
			t.Fatal(tc.cap, err)
		}
	}
	p := member(t, "tail")
	p[len(p)-8] ^= 1
	if err := finish(atTarEOF(t, p), 4); !errors.Is(err, gzip.ErrChecksum) || !errors.Is(err, errTrailingData) {
		t.Fatal(err)
	}
}

type failingSink struct{}

func (failingSink) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestSinkError(t *testing.T) {
	if err := compose(failingSink{}, "oak"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestInvalidAllowance(t *testing.T) {
	for _, cap := range []int64{-1, int64(^uint64(0) >> 1)} {
		g := atTarEOF(t, member(t, "tail"))
		if err := finish(g, cap); !errors.Is(err, errAllowance) {
			t.Fatal(err)
		}
		p, err := io.ReadAll(g)
		if err != nil || string(p) != "tail" {
			t.Fatal(string(p), err)
		}
	}
}
