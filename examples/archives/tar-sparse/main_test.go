package main

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"testing"
)

func fixture(t *testing.T) []byte {
	t.Helper()
	p, err := sparseArchive()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSparseLayout(t *testing.T) {
	p := fixture(t)
	if len(p) != 3072 || string(p[512:515]) != "ABC" || string(p[1024:1028]) != "next" {
		t.Fatal("unexpected physical layout")
	}
	r := tar.NewReader(bytes.NewReader(p))
	h, err := r.Next()
	if err != nil || h.Size != 9 || h.Typeflag != tar.TypeGNUSparse {
		t.Fatal(h, err)
	}
	body, err := io.ReadAll(r)
	if err != nil || !bytes.Equal(body, []byte{0, 0, 'A', 'B', 0, 0, 0, 'C', 0}) {
		t.Fatal(body, err)
	}
}

func TestSkipSparse(t *testing.T) {
	for _, n := range []int{0, 1, 3, 8, 9} {
		r := tar.NewReader(bytes.NewReader(fixture(t)))
		if _, err := r.Next(); err != nil {
			t.Fatal(err)
		}
		if _, err := io.ReadFull(r, make([]byte, n)); err != nil {
			t.Fatal(n, err)
		}
		h, err := r.Next()
		if err != nil || h.Name != "next" {
			t.Fatal(n, h, err)
		}
		p, err := io.ReadAll(r)
		if err != nil || string(p) != "end" {
			t.Fatal(n, string(p), err)
		}
		if _, err := r.Next(); err != io.EOF {
			t.Fatal(n, err)
		}
	}
}

func TestOverlappingSparseMap(t *testing.T) {
	p := fixture(t)
	copy(p[410:422], "00000000003\x00")
	checksum(p[:512])
	if _, err := tar.NewReader(bytes.NewReader(p)).Next(); !errors.Is(err, tar.ErrHeader) {
		t.Fatal(err)
	}
}

func TestGlobalPAX(t *testing.T) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	if err := w.WriteHeader(&tar.Header{Name: "global", Typeflag: tar.TypeXGlobalHeader, PAXRecords: map[string]string{"comment": "note"}}); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteHeader(&tar.Header{Name: "next", Mode: 0600}); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r := tar.NewReader(&b)
	h, err := r.Next()
	if err != nil || h.Typeflag != tar.TypeXGlobalHeader || h.PAXRecords["comment"] != "note" {
		t.Fatal(h, err)
	}
	p, err := io.ReadAll(r)
	if err != nil || len(p) != 0 {
		t.Fatal(p, err)
	}
	h, err = r.Next()
	if err != nil || h.Name != "next" || h.PAXRecords["comment"] != "" {
		t.Fatal(h, err)
	}
}
