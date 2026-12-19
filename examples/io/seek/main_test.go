package main

import (
	"io"
	"strings"
	"testing"
)

func TestSeekOrigins(t *testing.T) {
	r := strings.NewReader("ABCDEFGH")
	steps := []struct {
		offset int64
		whence int
		pos    int64
		value  string
	}{
		{2, io.SeekStart, 2, "C"},
		{1, io.SeekCurrent, 4, "E"},
		{-2, io.SeekEnd, 6, "G"},
	}
	for _, step := range steps {
		pos, err := r.Seek(step.offset, step.whence)
		if pos != step.pos || err != nil {
			t.Fatalf("seek: %d %v", pos, err)
		}
		p := make([]byte, 1)
		n, err := r.Read(p)
		if n != 1 || string(p[:n]) != step.value || err != nil {
			t.Fatalf("read: %d %q %v", n, p[:n], err)
		}
	}
}

func TestSeekBoundaries(t *testing.T) {
	r := strings.NewReader("ABCD")
	if _, err := r.Seek(-1, io.SeekStart); err == nil {
		t.Fatal("negative position accepted")
	}
	if _, err := r.Seek(0, 99); err == nil {
		t.Fatal("invalid origin accepted")
	}
	if pos, err := r.Seek(2, io.SeekEnd); pos != 6 || err != nil {
		t.Fatalf("seek beyond end: %d %v", pos, err)
	}
	p := make([]byte, 1)
	if n, err := r.Read(p); n != 0 || err != io.EOF {
		t.Fatalf("read beyond end: %d %v", n, err)
	}
	if pos, err := r.Seek(0, io.SeekStart); pos != 0 || err != nil {
		t.Fatalf("rewind: %d %v", pos, err)
	}
	if n, err := r.Read(p); n != 1 || p[0] != 'A' || err != nil {
		t.Fatalf("read after rewind: %d %q %v", n, p[:n], err)
	}
}
