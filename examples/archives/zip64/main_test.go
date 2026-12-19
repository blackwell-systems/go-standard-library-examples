package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"io"
	"io/fs"
	"testing"
)

func TestZIP64Offset(t *testing.T) {
	const prefix int64 = 1<<32 + 17
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	w.SetOffset(prefix)
	f, err := w.CreateHeader(&zip.FileHeader{Name: "oak", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(f, "leaf"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	p := b.Bytes()
	if !bytes.Contains(p, []byte{'P', 'K', 6, 6}) || !bytes.Contains(p, []byte{'P', 'K', 6, 7}) {
		t.Fatal("missing ZIP64 records")
	}
	central := bytes.Index(p, []byte{'P', 'K', 1, 2})
	if central < 0 {
		t.Fatal("missing central directory")
	}
	if binary.LittleEndian.Uint32(p[central+42:]) != ^uint32(0) {
		t.Fatal("missing offset sentinel")
	}
	r, err := zip.NewReader(shifted{prefix, bytes.NewReader(p)}, prefix+int64(len(p)))
	if err != nil {
		t.Fatal(err)
	}
	off, err := r.File[0].DataOffset()
	if err != nil || off != prefix+33 {
		t.Fatal(off, err)
	}
	got, err := fs.ReadFile(r, "oak")
	if err != nil || string(got) != "leaf" {
		t.Fatal(got, err)
	}
}
