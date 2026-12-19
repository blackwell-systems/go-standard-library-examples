package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"testing"
)

func TestFallbackAndOptional(t *testing.T) {
	for _, fast := range []bool{false, true} {
		m := newMinimum()
		var source fs.FS = m
		if fast {
			source = optimized{m}
		}
		data, err := fs.ReadFile(source, "dir/a")
		if err != nil || string(data) != "A" {
			t.Fatal(data, err)
		}
		data[0] = 'B'
		info, err := fs.Stat(source, "dir/a")
		if err != nil || info.Size() != 1 {
			t.Fatal(info, err)
		}
		entries, err := fs.ReadDir(source, "dir")
		if err != nil || len(entries) != 1 || entries[0].Name() != "a" {
			t.Fatal(entries, err)
		}
		if fast {
			if m.log != (counters{reads: 1, stats: 1, dirs: 1}) {
				t.Fatal(m.log)
			}
		} else if m.log != (counters{opens: 3, closes: 3}) {
			t.Fatal(m.log)
		}
		sub, err := fs.Sub(source, "dir")
		if err != nil {
			t.Fatal(err)
		}
		data, err = fs.ReadFile(sub, "a")
		if err != nil || string(data) != "A" {
			t.Fatal(data, err)
		}
		if fast && m.log.subs != 1 {
			t.Fatal(m.log)
		}
	}
}

func TestReadLinkAndLstat(t *testing.T) {
	m := newMinimum()
	if _, err := fs.ReadLink(m, "link"); !errors.Is(err, fs.ErrInvalid) {
		t.Fatal(err)
	}
	info, err := fs.Lstat(m, "link")
	if err != nil || !info.Mode().IsRegular() || m.log.opens != 1 ||
		m.log.closes != 1 {
		t.Fatal(info, err, m.log)
	}
	o := optimized{m}
	target, err := fs.ReadLink(o, "link")
	if err != nil || target != "dir/a" || m.log.links != 1 {
		t.Fatal(target, err, m.log)
	}
	info, err = fs.Lstat(o, "link")
	if err != nil || info.Mode()&fs.ModeSymlink == 0 || m.log.lstats != 1 {
		t.Fatal(info, err, m.log)
	}
	if same, err := fs.Sub(m, "."); err != nil || same != m {
		t.Fatal(same, err)
	}
	if _, err := fs.Sub(m, "missing"); err != nil {
		t.Fatal("fallback Sub need not check existence", err)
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
