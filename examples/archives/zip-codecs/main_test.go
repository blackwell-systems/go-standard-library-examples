package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"testing"
	"time"
)

func fixture(t *testing.T, method uint16) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := encode(&b, method); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func open(t *testing.T, p []byte) *zip.Reader {
	t.Helper()
	r, err := zip.NewReader(bytes.NewReader(p), int64(len(p)))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestBuiltInMethods(t *testing.T) {
	for _, method := range []uint16{zip.Store, zip.Deflate} {
		f := open(t, fixture(t, method)).File[0]
		p, err := readEntry(f)
		if err != nil || string(p) != "oak" || f.Method != method || f.UncompressedSize64 != 3 || f.Mode().Perm() != 0600 {
			t.Fatal(f.FileHeader, string(p), err)
		}
	}
}

func TestPrivateCodecScope(t *testing.T) {
	p := fixture(t, privateMethod)
	a, b := open(t, p), open(t, p)
	if _, err := readEntry(a.File[0]); !errors.Is(err, zip.ErrAlgorithm) {
		t.Fatal(err)
	}
	registerReader(a)
	got, err := readEntry(a.File[0])
	if err != nil || string(got) != "oak" {
		t.Fatal(string(got), err)
	}
	if _, err := readEntry(b.File[0]); !errors.Is(err, zip.ErrAlgorithm) {
		t.Fatal(err)
	}
	w := zip.NewWriter(io.Discard)
	if _, err := w.CreateHeader(&zip.FileHeader{Name: "x", Method: privateMethod}); !errors.Is(err, zip.ErrAlgorithm) {
		t.Fatal(err)
	}
}

func TestCompressorError(t *testing.T) {
	stop := errors.New("factory failure")
	w := zip.NewWriter(io.Discard)
	w.RegisterCompressor(privateMethod, func(io.Writer) (io.WriteCloser, error) {
		return nil, stop
	})
	if _, err := w.CreateHeader(&zip.FileHeader{Name: "x", Method: privateMethod}); !errors.Is(err, stop) {
		t.Fatal(err)
	}
}

func TestMetadata(t *testing.T) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	stamp := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	h := &zip.FileHeader{Name: "dir/", Modified: stamp, Method: zip.Store, Comment: "note"}
	h.SetMode(fs.ModeDir | 0750)
	if _, err := w.CreateHeader(h); err != nil {
		t.Fatal(err)
	}
	if err := w.SetComment("archive note"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r := open(t, b.Bytes())
	f := r.File[0]
	if r.Comment != "archive note" || f.Comment != "note" || !f.Modified.Equal(stamp) || !f.Mode().IsDir() || f.Mode().Perm() != 0750 {
		t.Fatal(r.Comment, f.FileHeader)
	}
	info := f.FileInfo()
	if info.Name() != "dir" || !info.IsDir() || info.Size() != 0 {
		t.Fatal(info)
	}
	rebuilt, err := zip.FileInfoHeader(info)
	if err != nil || rebuilt.Name != "dir" || rebuilt.Mode() != f.Mode() {
		t.Fatal(rebuilt, err)
	}
}
