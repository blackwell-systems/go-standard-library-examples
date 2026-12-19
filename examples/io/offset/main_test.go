package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestOffsetWriter(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := update(f); err != nil {
		t.Fatal(err)
	}
	p := make([]byte, 8)
	if n, err := f.ReadAt(p, 0); n != len(p) || err != nil || string(p) != "ABXY!ZGH" {
		t.Fatalf("file: %d %q %v", n, p[:n], err)
	}
	if pos, err := f.Seek(0, io.SeekCurrent); pos != 8 || err != nil {
		t.Fatalf("underlying position: %d %v", pos, err)
	}
	w := io.NewOffsetWriter(f, 2)
	if _, err := w.Seek(-1, io.SeekStart); err == nil {
		t.Fatal("negative relative position accepted")
	}
	if _, err := w.Seek(0, io.SeekEnd); err == nil {
		t.Fatal("SeekEnd accepted")
	}
	if _, err := w.WriteAt([]byte("X"), -1); err == nil {
		t.Fatal("negative offset accepted")
	}
	if pos, err := w.Seek(4, io.SeekStart); pos != 4 || err != nil {
		t.Fatalf("seek: %d %v", pos, err)
	}
	if n, err := w.Write([]byte("1234")); n != 4 || err != nil {
		t.Fatalf("extend: %d %v", n, err)
	}
	st, err := f.Stat()
	if err != nil || st.Size() != 10 {
		t.Fatalf("size: %v %v", st, err)
	}
}

type failingWriterAt struct{ err error }

func (w failingWriterAt) WriteAt([]byte, int64) (int, error) {
	return 1, w.err
}

func TestOffsetPartialWrite(t *testing.T) {
	failure := errors.New("write failure")
	w := io.NewOffsetWriter(failingWriterAt{failure}, 2)
	if n, err := w.Write([]byte("XY")); n != 1 || err != failure {
		t.Fatalf("write: %d %v", n, err)
	}
	if pos, err := w.Seek(0, io.SeekCurrent); pos != 1 || err != nil {
		t.Fatalf("position: %d %v", pos, err)
	}
}
