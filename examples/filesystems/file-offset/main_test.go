package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type rejectingWriter struct {
	err error
}

func (w rejectingWriter) Write(p []byte) (int, error) {
	return min(1, len(p)), w.err
}

func TestOffsetAndCopy(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "data-")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	if _, err := f.WriteString("abcdef"); err != nil {
		t.Fatal(err)
	}
	at, next, err := sample(f)
	if err != nil || at != "de" || next != "bc" {
		t.Fatal(at, next, err)
	}
	b := make([]byte, 3)
	n, err := f.ReadAt(b, 5)
	if n != 1 || err != io.EOF || b[0] != 'f' {
		t.Fatal(n, err, b)
	}
	pos, err := f.Seek(0, io.SeekCurrent)
	if err != nil || pos != 3 {
		t.Fatal(pos, err)
	}
	cause := errors.New("destination failed")
	written, err := io.Copy(rejectingWriter{err: cause}, f)
	if written != 1 || !errors.Is(err, cause) {
		t.Fatal(written, err)
	}
}

func TestAppendWriteAt(t *testing.T) {
	f, err := os.OpenFile(filepath.Join(t.TempDir(), "data"),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	if n, err := f.WriteAt([]byte("x"), 0); n != 0 || err == nil {
		t.Fatal(n, err)
	}
}

func TestOutput(t *testing.T) {
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q, want %q", b.Bytes(), want)
	}
}
