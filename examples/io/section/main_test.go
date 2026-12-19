package main

import (
	"io"
	"strings"
	"testing"
)

func TestSection(t *testing.T) {
	src := strings.NewReader("ABCDEFGH")
	r := io.NewSectionReader(src, 2, 4)
	outer, off, size := r.Outer()
	if outer != src || off != 2 || size != 4 || r.Size() != 4 {
		t.Fatal("unexpected section metadata")
	}
	p := make([]byte, 3)
	if n, err := r.ReadAt(p, 2); n != 2 || err != io.EOF || string(p[:n]) != "EF" {
		t.Fatalf("ReadAt: %d %q %v", n, p[:n], err)
	}
	if n, err := r.Read(p); n != 3 || err != nil || string(p[:n]) != "CDE" {
		t.Fatalf("Read: %d %q %v", n, p[:n], err)
	}
	if pos, err := r.Seek(-2, io.SeekEnd); pos != 2 || err != nil {
		t.Fatalf("Seek: %d %v", pos, err)
	}
	data, err := io.ReadAll(r)
	if string(data) != "EF" || err != nil || src.Len() != 8 {
		t.Fatalf("rest: %q %v source len=%d", data, err, src.Len())
	}
}

func TestSectionBounds(t *testing.T) {
	r := io.NewSectionReader(strings.NewReader("ABCDEFGH"), 2, 4)
	p := make([]byte, 1)
	for _, off := range []int64{-1, 4, 5} {
		if n, err := r.ReadAt(p, off); n != 0 || err != io.EOF {
			t.Fatalf("ReadAt %d: %d %v", off, n, err)
		}
	}
	if _, err := r.Seek(-1, io.SeekStart); err == nil {
		t.Fatal("seek before section accepted")
	}
	if _, err := r.Seek(0, 99); err == nil {
		t.Fatal("invalid origin accepted")
	}
	if pos, err := r.Seek(1, io.SeekEnd); pos != 5 || err != nil {
		t.Fatalf("seek past end: %d %v", pos, err)
	}
	if n, err := r.Read(p); n != 0 || err != io.EOF {
		t.Fatalf("read past end: %d %v", n, err)
	}
}

func TestSectionDoesNotProveSourceLength(t *testing.T) {
	r := io.NewSectionReader(strings.NewReader("ABC"), 2, 4)
	p := make([]byte, 4)
	if n, err := r.ReadAt(p, 0); n != 1 || err != io.EOF || r.Size() != 4 {
		t.Fatalf("short source: %d %v size=%d", n, err, r.Size())
	}
}
