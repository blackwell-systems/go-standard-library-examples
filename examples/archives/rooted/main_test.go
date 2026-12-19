package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var wide = limits{names: 100, entry: 100, total: 1000, input: 1 << 20}

// attempt extracts into a new directory and checks that a failure leaves
// nothing behind.
func attempt(t *testing.T, lim limits, fill func(*extractor) error) (string, error) {
	t.Helper()
	parent := t.TempDir()
	dir, err := extract(parent, lim, fill)
	if err != nil {
		rest, readErr := os.ReadDir(parent)
		if dir != "" || readErr != nil || len(rest) != 0 {
			t.Fatal(dir, rest, readErr)
		}
	}
	return dir, err
}

func TestNames(t *testing.T) {
	for _, name := range []string{"", ".", "./a", "a/../b", "a//b", "a/", "/a", "../a", `a\b`, "a\x00b", "a\nb", strings.Repeat("a", 201)} {
		x := extractor{lim: wide, names: make(map[string]claimed)}
		if err := x.claim(name, false); !errors.Is(err, errName) {
			t.Errorf("%q: %v", name, err)
		}
	}
	for _, tc := range []struct {
		names []string // a directory ends in a slash
		want  error
	}{
		{[]string{"d/", "d/a", "d/b", "d/"}, nil},
		{[]string{"d/a", "d/"}, nil},
		{[]string{"a", "a"}, errConflict},
		{[]string{"a", "A"}, errConflict},
		{[]string{"a", "a/b"}, errConflict},
		{[]string{"a/b", "a"}, errConflict},
		{[]string{"a/b", "A/c"}, errConflict},
		{[]string{"É", "é"}, errConflict},
	} {
		x := extractor{lim: wide, names: make(map[string]claimed)}
		var err error
		for _, name := range tc.names {
			if err == nil {
				name, dir := strings.CutSuffix(name, "/")
				err = x.claim(name, dir)
			}
		}
		if !errors.Is(err, tc.want) {
			t.Errorf("%q: %v", tc.names, err)
		}
	}
}

func TestLimits(t *testing.T) {
	two := func(a, b int) []func(*extractor) error {
		return []func(*extractor) error{
			tarOf(file("d/a", int64(a)), file("b", int64(b))),
			zipOf(member{"d/a", 0600, a}, member{"b", 0600, b}),
		}
	}
	lim := limits{names: 3, entry: 6, total: 10, input: 4096}
	for _, fill := range two(6, 4) {
		if _, err := attempt(t, lim, fill); err != nil {
			t.Fatal(err)
		}
	}
	for _, size := range [][2]int{{7, 1}, {6, 5}} {
		for _, fill := range two(size[0], size[1]) {
			if _, err := attempt(t, lim, fill); !errors.Is(err, errLimit) {
				t.Fatal(size, err)
			}
		}
	}
	lim.names = 2
	for _, fill := range two(1, 1) {
		if _, err := attempt(t, lim, fill); !errors.Is(err, errLimit) {
			t.Fatal(err)
		}
	}
	// Two entries with bodies of one block and the end take 3072 bytes.
	lim.names = 3
	for input, want := range map[int64]error{3072: nil, 3071: errLimit, 2048: errLimit, 1024: errLimit, 512: errLimit} {
		lim.input = input
		if _, err := attempt(t, lim, two(1, 1)[0]); !errors.Is(err, want) {
			t.Fatal(input, err)
		}
	}
}

func TestContents(t *testing.T) {
	for _, fill := range []func(*extractor) error{
		tarOf(tar.Header{Name: "d/", Typeflag: tar.TypeDir, Mode: 0777}, file("d/a", 3), file("empty", 0)),
		zipOf(member{"d/", fs.ModeDir | 0777, 0}, member{"d/a", 0600, 3}, member{"empty", 0, 0}),
	} {
		dir, err := attempt(t, wide, fill)
		if err != nil {
			t.Fatal(err)
		}
		p, err := os.ReadFile(filepath.Join(dir, "d", "a"))
		if err != nil || string(p) != "xxx" {
			t.Fatal(string(p), err)
		}
		p, err = os.ReadFile(filepath.Join(dir, "empty"))
		if err != nil || len(p) != 0 {
			t.Fatal(p, err)
		}
	}
}

func TestZIPKinds(t *testing.T) {
	for _, m := range []member{
		{"a", fs.ModeSymlink, 1}, {"a/", fs.ModeSymlink, 0}, {"a", fs.ModeDir, 0}, {"a", fs.ModeNamedPipe, 0}, {"a", fs.ModeDevice, 0},
	} {
		if _, err := attempt(t, wide, zipOf(m)); !errors.Is(err, errKind) {
			t.Fatal(m, err)
		}
	}
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	if _, err := w.CreateRaw(&zip.FileHeader{Name: "a", Flags: 1}); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	_, err := attempt(t, wide, func(x *extractor) error {
		return x.fromZIP(bytes.NewReader(b.Bytes()), int64(b.Len()))
	})
	if !errors.Is(err, errKind) {
		t.Fatal(err)
	}
}

func TestDamagedEnd(t *testing.T) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	for extra, want := range map[string]error{"": nil, "\x00\x00": nil, "\x00x": errTrailing} {
		_, err := attempt(t, wide, func(x *extractor) error {
			return x.fromTAR(io.MultiReader(bytes.NewReader(b.Bytes()), strings.NewReader(extra)))
		})
		if !errors.Is(err, want) {
			t.Fatalf("%q: %v", extra, err)
		}
	}
	failed := errors.New("source failed")
	_, err := attempt(t, wide, func(x *extractor) error {
		return x.fromTAR(io.MultiReader(bytes.NewReader(b.Bytes()), failing{failed}))
	})
	if !errors.Is(err, failed) {
		t.Fatal(err)
	}
}

type failing struct{ err error }

func (f failing) Read([]byte) (int, error) { return 0, f.err }

// An existing file is never replaced.
func TestExclusive(t *testing.T) {
	_, err := attempt(t, wide, func(x *extractor) error {
		if err := x.root.WriteFile("a", []byte("old"), 0600); err != nil {
			return err
		}
		err := tarOf(file("a", 3))(x)
		p, readErr := x.root.ReadFile("a")
		if readErr != nil || string(p) != "old" {
			t.Fatal(string(p), readErr)
		}
		return err
	})
	if !errors.Is(err, fs.ErrExist) {
		t.Fatal(err)
	}
}

func TestGlobalRecord(t *testing.T) {
	global := tar.Header{Name: "pax_global_header", Typeflag: tar.TypeXGlobalHeader, PAXRecords: map[string]string{"comment": "a"}}
	if _, err := attempt(t, wide, tarOf(global, file("a", 1))); !errors.Is(err, errKind) {
		t.Fatal(err)
	}
}
