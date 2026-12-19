package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"testing"
)

func fixture(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := stored(&b, []byte("abc")); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func openArchive(t *testing.T, p []byte) *zip.Reader {
	t.Helper()
	r, err := zip.NewReader(bytes.NewReader(p), int64(len(p)))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestStoredLayout(t *testing.T) {
	p := fixture(t)
	if len(p) != 103 {
		t.Fatal(len(p))
	}
	for _, c := range []struct {
		offset    int
		signature uint32
	}{
		{0, 0x04034b50}, {34, 0x02014b50}, {81, 0x06054b50},
	} {
		if binary.LittleEndian.Uint32(p[c.offset:]) != c.signature {
			t.Fatal(c)
		}
	}
	if binary.LittleEndian.Uint32(p[93:]) != 47 || binary.LittleEndian.Uint32(p[97:]) != 34 {
		t.Fatal("central directory coordinates")
	}
	r := openArchive(t, p)
	if len(r.File) != 1 {
		t.Fatal(len(r.File))
	}
	f := r.File[0]
	off, err := f.DataOffset()
	if err != nil || off != 31 || f.Flags != 0 || f.CRC32 != 0x352441c2 {
		t.Fatal(off, f.Flags, f.CRC32, err)
	}
	got, err := readEntry(f)
	if err != nil || string(got) != "abc" {
		t.Fatal(string(got), err)
	}
}

func TestChecksumAtCompletion(t *testing.T) {
	p := fixture(t)
	p[31] = 'z'
	f := openArchive(t, p).File[0]
	r, err := f.Open()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := readEntry(f)
	if string(got) != "zbc" || !errors.Is(err, zip.ErrChecksum) {
		t.Fatal(string(got), err)
	}
}

func TestRawCopyDoesNotVerify(t *testing.T) {
	p := fixture(t)
	p[31] = 'z'
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	if err := w.Copy(openArchive(t, p).File[0]); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := readEntry(openArchive(t, b.Bytes()).File[0])
	if string(got) != "zbc" || !errors.Is(err, zip.ErrChecksum) {
		t.Fatal(string(got), err)
	}
}

func TestZeroCRCWithoutDescriptor(t *testing.T) {
	for _, body := range []string{"abc", "zbc"} {
		p := fixture(t)
		copy(p[31:34], body)
		binary.LittleEndian.PutUint32(p[14:], 0)
		binary.LittleEndian.PutUint32(p[50:], 0)
		f := openArchive(t, p).File[0]
		if f.Flags&8 != 0 || f.CRC32 != 0 {
			t.Fatal(f.Flags, f.CRC32)
		}
		got, err := readEntry(f)
		if string(got) != body || err != nil {
			t.Fatal(string(got), err)
		}
	}
}

func TestDuplicateNames(t *testing.T) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, body := range []string{"x", "y"} {
		f, err := w.Create("entry")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(f, body); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r := openArchive(t, b.Bytes())
	if len(r.File) != 2 {
		t.Fatal(len(r.File))
	}
	for i, want := range []string{"x", "y"} {
		got, err := readEntry(r.File[i])
		if err != nil || string(got) != want {
			t.Fatal(string(got), err)
		}
	}
	got, err := fs.ReadFile(r, "entry")
	if err != nil || string(got) != "x" {
		t.Fatal(string(got), err)
	}
	if _, err := fs.ReadDir(r, "."); err == nil {
		t.Fatal("duplicate directory listing succeeded")
	}
}
