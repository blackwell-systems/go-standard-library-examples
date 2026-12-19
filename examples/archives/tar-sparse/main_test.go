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
	p, err := sparseArchive(9)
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

// A sparse entry in the PAX format keeps the type of a regular file.
func TestPAXSparseType(t *testing.T) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	if err := w.WriteHeader(&tar.Header{Name: "a", Typeflag: tar.TypeReg, Size: 3, PAXRecords: map[string]string{
		"XNU.sparse.numblocks": "2", "XNU.sparse.map": "2,2,7,1", "XNU.sparse.size": "9",
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "ABC"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	p := bytes.ReplaceAll(b.Bytes(), []byte("XNU.sparse"), []byte("GNU.sparse"))
	r := tar.NewReader(bytes.NewReader(p))
	h, err := r.Next()
	if err != nil || h.Typeflag != tar.TypeReg || h.Size != 9 {
		t.Fatal(h, err)
	}
	body, err := io.ReadAll(r)
	if err != nil || !bytes.Equal(body, []byte{0, 0, 'A', 'B', 0, 0, 0, 'C', 0}) {
		t.Fatal(body, err)
	}
}

// The writer accepts the sparse type but has no sparse map to write.
func TestSparseTypeWritten(t *testing.T) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	if err := w.WriteHeader(&tar.Header{Name: "a", Typeflag: tar.TypeGNUSparse, Size: 3}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "ABC"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r := tar.NewReader(&b)
	if _, err := r.Next(); err == nil {
		_, err = io.ReadAll(r)
		if err == nil {
			t.Fatal("entry is readable")
		}
	}
}
