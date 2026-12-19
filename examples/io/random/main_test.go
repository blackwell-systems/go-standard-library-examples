package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadAt(t *testing.T) {
	r := strings.NewReader("ABCDEFGH")
	p := make([]byte, 3)
	for _, c := range []struct {
		off  int64
		want string
		err  error
	}{
		{2, "CDE", nil},
		{5, "FGH", nil},
		{6, "GH", io.EOF},
		{8, "", io.EOF},
	} {
		n, err := r.ReadAt(p, c.off)
		if string(p[:n]) != c.want || err != c.err {
			t.Fatalf("at %d: %q %v", c.off, p[:n], err)
		}
	}
	if _, err := r.ReadAt(p, -1); err == nil {
		t.Fatal("negative offset accepted")
	}
	n, err := r.Read(p)
	if string(p[:n]) != "ABC" || err != nil {
		t.Fatalf("sequential read: %q %v", p[:n], err)
	}
}

func TestParallelReadAt(t *testing.T) {
	r := strings.NewReader("ABCDEFGH")
	for _, c := range []struct {
		off  int64
		want string
	}{{0, "AB"}, {2, "CD"}, {4, "EF"}, {6, "GH"}} {
		t.Run(c.want, func(t *testing.T) {
			t.Parallel()
			p := make([]byte, 2)
			n, err := r.ReadAt(p, c.off)
			if n != len(p) || err != nil || string(p) != c.want {
				t.Fatalf("got %d %q %v", n, p[:n], err)
			}
		})
	}
}

func TestWriteAt(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	})
	if _, err := f.Write([]byte("ABCDEFGH")); err != nil {
		t.Fatal(err)
	}
	if n, err := f.WriteAt([]byte("XY"), 2); n != 2 || err != nil {
		t.Fatalf("write: %d %v", n, err)
	}
	if pos, err := f.Seek(0, io.SeekCurrent); pos != 8 || err != nil {
		t.Fatalf("position: %d %v", pos, err)
	}
	if _, err := f.WriteAt([]byte("Z"), -1); err == nil {
		t.Fatal("negative offset accepted")
	}
	p := make([]byte, 8)
	if n, err := f.ReadAt(p, 0); n != len(p) || err != nil || string(p) != "ABXYEFGH" {
		t.Fatalf("file: %d %q %v", n, p[:n], err)
	}
}
