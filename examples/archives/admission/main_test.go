package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"testing"
)

type item struct {
	name, body string
	dir        bool
}

func tarBytes(t *testing.T, entries ...item) []byte {
	t.Helper()
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for _, e := range entries {
		h := &tar.Header{Name: e.name, Mode: 0600, Size: int64(len(e.body))}
		if e.dir {
			h.Typeflag = tar.TypeDir
		}
		if err := w.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, e.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func zipBytes(t *testing.T, entries ...item) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Store}
		if e.dir {
			h.SetMode(fs.ModeDir | 0700)
		} else {
			h.SetMode(0600)
		}
		f, err := w.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(f, e.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestAdmission(t *testing.T) {
	entries := []item{{"dir/", "", true}, {"dir/oak", "oak", false}, {"empty", "", false}}
	for _, p := range []struct {
		make  func(*testing.T, ...item) []byte
		admit func([]byte) (map[string]node, error)
	}{{tarBytes, admitTAR}, {zipBytes, admitZIP}} {
		got, err := p.admit(p.make(t, entries...))
		if err != nil || len(got) != 3 || !got["dir"].directory || string(got["dir/oak"].body) != "oak" || len(got["empty"].body) != 0 {
			t.Fatal(got, err)
		}
	}
}

func TestNames(t *testing.T) {
	for _, name := range []string{"", ".", "../oak", "/oak", "dir//oak", "dir/./oak", "dir/../oak", `dir\oak`, "Oak", "oak.", ".oak", "dir/..", "oak/", "café"} {
		if _, err := logicalName(name, false); !errors.Is(err, errName) {
			t.Fatal(name, err)
		}
	}
	for _, name := range []string{"dir", "dir//", "/"} {
		if _, err := logicalName(name, true); !errors.Is(err, errName) {
			t.Fatal(name, err)
		}
	}
	// Invalid raw names are rejected before accepting a normalized view.
	p := zipBytes(t, item{"dir/./oak", "oak", false})
	if got, err := admitZIP(p); got != nil || !errors.Is(err, errName) {
		t.Fatal(got, err)
	}
}

func TestBudgetsAndConflicts(t *testing.T) {
	for _, c := range []struct {
		entries []item
		want    error
	}{
		{[]item{{"oak", "12345678", false}, {"elm", "1234", false}}, nil},
		{[]item{{"oak", "123456789", false}}, errBudget},
		{[]item{{"oak", "12345678", false}, {"elm", "12345", false}}, errBudget},
		{[]item{{"oak", "", false}, {"oak", "", false}}, errConflict},
		{[]item{{"dir/oak", "", false}}, errConflict},
		{[]item{{"dir", "", false}, {"dir/oak", "", false}}, errConflict},
		{[]item{{"a", "", false}, {"b", "", false}, {"c", "", false}, {"d", "", false}, {"e", "", false}, {"f", "", false}, {"g", "", false}}, errBudget},
	} {
		for _, p := range []struct {
			make  func(*testing.T, ...item) []byte
			admit func([]byte) (map[string]node, error)
		}{{tarBytes, admitTAR}, {zipBytes, admitZIP}} {
			got, err := p.admit(p.make(t, c.entries...))
			if !errors.Is(err, c.want) || (got == nil) != (c.want != nil) {
				t.Fatal(c, got, err)
			}
		}
	}
	for _, admit := range []func([]byte) (map[string]node, error){admitTAR, admitZIP} {
		if got, err := admit(make([]byte, inputCap+1)); got != nil || !errors.Is(err, errBudget) {
			t.Fatal(got, err)
		}
	}
}

func TestKinds(t *testing.T) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	if err := w.WriteHeader(&tar.Header{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "oak"}); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := admitTAR(b.Bytes()); got != nil || !errors.Is(err, errKind) {
		t.Fatal(got, err)
	}
	for _, name := range []string{"link", "link/"} {
		b.Reset()
		z := zip.NewWriter(&b)
		h := &zip.FileHeader{Name: name, Method: zip.Store}
		h.SetMode(fs.ModeSymlink | 0777)
		if _, err := z.CreateHeader(h); err != nil {
			t.Fatal(err)
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		if got, err := admitZIP(b.Bytes()); got != nil || !errors.Is(err, errKind) {
			t.Fatal(got, err)
		}
	}
}

func TestTerminalErrors(t *testing.T) {
	p := zipBytes(t, item{"oak", "oak", false}, item{"elm", "elm", false})
	z, err := zip.NewReader(bytes.NewReader(p), int64(len(p)))
	if err != nil {
		t.Fatal(err)
	}
	off, err := z.File[1].DataOffset()
	if err != nil {
		t.Fatal(err)
	}
	p[off] ^= 1
	if got, err := admitZIP(p); got != nil || !errors.Is(err, zip.ErrChecksum) {
		t.Fatal(got, err)
	}
	q := tarBytes(t, item{"oak", "oak", false})[:513]
	if got, err := admitTAR(q); got != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(got, err)
	}
}

func TestActualBodyCap(t *testing.T) {
	s := stage{nodes: make(map[string]node), used: 11}
	if err := s.read("oak", bytes.NewBufferString("ab"), 1); !errors.Is(err, errBudget) || len(s.nodes) != 0 || s.used != 11 {
		t.Fatal(s, err)
	}
	if err := s.read("oak", bytes.NewBufferString("a"), 1); err != nil || s.used != 12 {
		t.Fatal(s, err)
	}
}
