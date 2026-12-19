package main

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func archive(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := writeEntry(&b, strings.Repeat("Q", 513)); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestLayout(t *testing.T) {
	b := archive(t)
	if len(b) != 2560 || string(b[257:262]) != "ustar" || string(b[124:135]) != "00000001001" {
		t.Fatal("header or record layout")
	}
	if !bytes.Equal(b[512:1025], bytes.Repeat([]byte{'Q'}, 513)) || !bytes.Equal(b[1025:], make([]byte, 1535)) {
		t.Fatal("body, padding or end records")
	}
}

func TestTruncation(t *testing.T) {
	b := archive(t)
	for _, tc := range []struct {
		end, count int
		err        error
	}{
		{512, 0, io.ErrUnexpectedEOF},
		{1024, 512, io.ErrUnexpectedEOF},
		{1025, 513, nil}, {1026, 513, nil}, {1536, 513, nil},
		{2048, 513, nil}, {2560, 513, nil},
	} {
		n := 0
		err := walk(bytes.NewReader(b[:tc.end]), func(_ *tar.Header, r io.Reader) error {
			p, err := io.ReadAll(r)
			n = len(p)
			return err
		})
		if n != tc.count || !errors.Is(err, tc.err) {
			t.Fatal(tc.end, n, err)
		}
	}
}

func TestInvalidEndRecord(t *testing.T) {
	b := archive(t)
	b[2048] = 1
	err := walk(bytes.NewReader(b), func(_ *tar.Header, r io.Reader) error {
		_, err := io.Copy(io.Discard, r)
		return err
	})
	if !errors.Is(err, tar.ErrHeader) {
		t.Fatal(err)
	}
}

func TestEntryBoundary(t *testing.T) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for _, name := range []string{"one", "two"} {
		if err := w.WriteHeader(&tar.Header{Name: name, Size: 3, Mode: 0600}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, name); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r := tar.NewReader(&b)
	h, err := r.Next()
	if err != nil || h.Name != "one" {
		t.Fatal(h, err)
	}
	if n, err := r.Read(make([]byte, 1)); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	h, err = r.Next() // discards unread body and padding
	if err != nil || h.Name != "two" {
		t.Fatal(h, err)
	}
	p, err := io.ReadAll(r)
	if err != nil || string(p) != "two" {
		t.Fatal(string(p), err)
	}
	if _, err := r.Next(); err != io.EOF {
		t.Fatal(err)
	}
}

func TestRecoverableFlush(t *testing.T) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	if err := w.WriteHeader(&tar.Header{Name: "a", Size: 3}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "a"); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(); err == nil {
		t.Fatal("incomplete flush succeeded")
	}
	if _, err := io.WriteString(w, "bc"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestFailedClose(t *testing.T) {
	w := tar.NewWriter(io.Discard)
	if err := w.WriteHeader(&tar.Header{Name: "a", Size: 3}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "a"); err != nil {
		t.Fatal(err)
	}
	if w.Close() == nil || w.Close() != nil {
		t.Fatal("close sequence")
	}
	if _, err := io.WriteString(w, "bc"); !errors.Is(err, tar.ErrWriteAfterClose) {
		t.Fatal(err)
	}
}

func TestWriteTooLong(t *testing.T) {
	w := tar.NewWriter(io.Discard)
	if err := w.WriteHeader(&tar.Header{Name: "a", Size: 3}); err != nil {
		t.Fatal(err)
	}
	n, err := io.WriteString(w, "abcd")
	if n != 3 || !errors.Is(err, tar.ErrWriteTooLong) {
		t.Fatal(n, err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestVisitorError(t *testing.T) {
	stop := errors.New("stop")
	if err := walk(bytes.NewReader(archive(t)), func(*tar.Header, io.Reader) error {
		return stop
	}); !errors.Is(err, stop) {
		t.Fatal(err)
	}
}
