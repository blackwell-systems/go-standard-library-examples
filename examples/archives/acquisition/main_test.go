package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestRegularTree(t *testing.T) {
	var b bytes.Buffer
	if err := writeTAR(&b, source()); err != nil {
		t.Fatal(err)
	}
	r := tar.NewReader(&b)
	h, err := r.Next()
	if err == nil && h.Typeflag == tar.TypeDir {
		if h.Name != "dir/" {
			t.Fatal(h)
		}
		h, err = r.Next()
	}
	if err != nil || h.Name != "dir/report" || h.Typeflag != tar.TypeReg || h.Size != 3 || h.Mode != 0600 {
		t.Fatal(h, err)
	}
	p, err := io.ReadAll(r)
	if err != nil || string(p) != "oak" {
		t.Fatal(string(p), err)
	}
	if _, err := r.Next(); err != io.EOF {
		t.Fatal(err)
	}
	b.Reset()
	if err := writeZIP(&b, source()); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var regular []*zip.File
	for _, f := range z.File {
		if f.Mode().IsDir() {
			if f.Name != "dir/" || f.Method != zip.Store {
				t.Fatal(f)
			}
			continue
		}
		regular = append(regular, f)
	}
	if len(regular) != 1 || regular[0].Name != "dir/report" || regular[0].Method != zip.Deflate || regular[0].Mode().Perm() != 0600 {
		t.Fatal(regular)
	}
	p, err = fs.ReadFile(z, "dir/report")
	if err != nil || string(p) != "oak" {
		t.Fatal(string(p), err)
	}
}

func TestSpecialType(t *testing.T) {
	f := fstest.MapFS{"pipe": {Mode: fs.ModeNamedPipe | 0600}}
	for _, write := range []func(io.Writer, fs.FS) error{writeTAR, writeZIP} {
		if err := write(io.Discard, f); err == nil {
			t.Fatal("accepted FIFO")
		}
	}
}

var errClose = errors.New("source close")
var errRead = errors.New("source read")

type wrappedFS struct {
	fs.FS
	failRead bool
	closes   int
}

func (s *wrappedFS) Open(name string) (fs.File, error) {
	f, err := s.FS.Open(name)
	if err != nil || name != "dir/report" {
		return f, err
	}
	return &wrappedFile{File: f, owner: s}, nil
}

type wrappedFile struct {
	fs.File
	owner *wrappedFS
}

func (f *wrappedFile) Read(p []byte) (int, error) {
	if f.owner.failRead {
		return 0, errRead
	}
	return f.File.Read(p)
}
func (f *wrappedFile) Close() error {
	f.owner.closes++
	return errors.Join(f.File.Close(), errClose)
}

func TestSourceClose(t *testing.T) {
	for _, write := range []func(io.Writer, fs.FS) error{writeTAR, writeZIP} {
		s := &wrappedFS{FS: source()}
		if err := write(io.Discard, s); err != nil || s.closes != 1 {
			t.Fatal(err, s.closes)
		}
		s = &wrappedFS{FS: source(), failRead: true}
		if err := write(io.Discard, s); !errors.Is(err, errRead) || errors.Is(err, errClose) || s.closes != 1 {
			t.Fatal(err, s.closes)
		}
	}
	for _, fail := range []bool{false, true} {
		s := &wrappedFS{FS: source(), failRead: fail}
		err := copyOwned(io.Discard, s, "dir/report")
		if !errors.Is(err, errClose) || errors.Is(err, errRead) != fail || s.closes != 1 {
			t.Fatal(err, s.closes)
		}
	}
}

func TestLinkHeaders(t *testing.T) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for _, typ := range []byte{tar.TypeSymlink, tar.TypeLink} {
		if err := w.WriteHeader(&tar.Header{Name: "link", Typeflag: typ, Linkname: "report", Mode: 0600}); err != nil {
			t.Fatal(err)
		}
		if n, err := w.Write([]byte("x")); n != 0 || !errors.Is(err, tar.ErrWriteTooLong) {
			t.Fatal(n, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r := tar.NewReader(&b)
	for _, typ := range []byte{tar.TypeSymlink, tar.TypeLink} {
		h, err := r.Next()
		if err != nil || h.Typeflag != typ || h.Linkname != "report" || h.Size != 0 {
			t.Fatal(h, err)
		}
		p, err := io.ReadAll(r)
		if err != nil || len(p) != 0 {
			t.Fatal(p, err)
		}
	}
}
