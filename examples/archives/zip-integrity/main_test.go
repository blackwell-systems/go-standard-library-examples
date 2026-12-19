package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"hash/crc32"
	"io"
	"testing"
)

// declared returns a stored entry with the body "abc" and a chosen size
// and checksum in its header.
func declared(t *testing.T, size uint64, sum uint32) *zip.File {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, err := w.CreateRaw(&zip.FileHeader{Name: "a", CRC32: sum, CompressedSize64: 3, UncompressedSize64: size})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(f, "abc"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil {
		t.Fatal(err)
	}
	return r.File[0]
}

func TestDeclaredSize(t *testing.T) {
	sum := crc32.ChecksumIEEE([]byte("abc"))
	for _, tc := range []struct {
		size  uint64
		limit int64
		want  error
	}{
		{3, 3, nil}, {3, 8, nil}, {3, 2, errTooLarge},
		{2, 8, zip.ErrFormat}, {4, 8, io.ErrUnexpectedEOF}, {1 << 40, 8, io.ErrUnexpectedEOF},
	} {
		p, err := readEntry(declared(t, tc.size, sum), tc.limit)
		if !errors.Is(err, tc.want) || tc.want == nil && string(p) != "abc" {
			t.Fatal(tc, p, err)
		}
	}
}

func TestZeroChecksumWithoutDescriptor(t *testing.T) {
	if p, err := readEntry(declared(t, 3, 0), 8); string(p) != "abc" || err != nil {
		t.Fatal(p, err)
	}
	if _, err := readEntry(declared(t, 3, 1), 8); !errors.Is(err, zip.ErrChecksum) {
		t.Fatal(err)
	}
}
