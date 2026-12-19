package main

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"testing"
)

func TestOffset(t *testing.T) {
	b := bytes.NewBufferString("prefix")
	if err := appended(b, int64(b.Len())); err != nil {
		t.Fatal(err)
	}
	p := b.Bytes()
	r, err := zip.NewReader(bytes.NewReader(p), int64(len(p)))
	if err != nil {
		t.Fatal(err)
	}
	off, err := r.File[0].DataOffset()
	if err != nil || off != 39 || string(p[off:off+4]) != "leaf" {
		t.Fatal(off, err)
	}
	if got, err := fs.ReadFile(r, "oak"); err != nil || string(got) != "leaf" {
		t.Fatal(got, err)
	}
}

func TestEncodingFlag(t *testing.T) {
	for _, c := range []struct {
		name          string
		nonUTF8, flag bool
	}{{"oak", false, false}, {"café", false, true}, {"café", true, false}, {"\xff", true, false}} {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		if _, err := w.CreateHeader(&zip.FileHeader{Name: c.name, NonUTF8: c.nonUTF8, Method: zip.Store}); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		r, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
		if err != nil {
			t.Fatal(err)
		}
		f := r.File[0]
		if f.Name != c.name || (f.Flags&0x800 != 0) != c.flag {
			t.Fatal(c, f.Name, f.Flags)
		}
	}
}

func TestFlushAndClose(t *testing.T) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, err := w.CreateHeader(&zip.FileHeader{Name: "oak", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(f, "leaf"); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if b.Len() == 0 {
		t.Fatal("no flushed bytes")
	}
	if _, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len())); err == nil {
		t.Fatal("unfinalized archive opened")
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len())); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err == nil {
		t.Fatal("second close succeeded")
	}
}
