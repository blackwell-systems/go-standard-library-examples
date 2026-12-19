package main

import (
	"bytes"
	"debug/buildinfo"
	"os"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"testing"
)

func TestSelfRead(t *testing.T) {
	a, b, err := inspect()
	if err != nil {
		t.Fatal(err)
	}
	if a.GoVersion == "" || a.GoVersion != b.GoVersion {
		t.Fatal("version mismatch")
	}
	p, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	c, err := buildinfo.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(b, c) {
		t.Fatal("file and ReaderAt disagree")
	}
	if _, err := f.Stat(); err != nil {
		t.Fatal("borrowed source closed")
	}
}

func TestSetting(t *testing.T) {
	info := &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "CGO_CFLAGS"}}}
	if v, ok := setting(info, "CGO_CFLAGS"); v != "" || !ok {
		t.Fatal(v, ok)
	}
	if v, ok := setting(info, "vcs.revision"); v != "" || ok {
		t.Fatal(v, ok)
	}
}

func TestInvalid(t *testing.T) {
	if _, err := buildinfo.Read(bytes.NewReader([]byte("not an executable"))); err == nil {
		t.Fatal("accepted invalid binary")
	}
	if _, err := buildinfo.ReadFile(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("accepted absent file")
	}
	if _, err := debug.ParseBuildInfo("build\tmissing-equals\n"); err == nil {
		t.Fatal("accepted malformed setting")
	}
}

func TestGolden(t *testing.T) {
	var out bytes.Buffer
	if err := run(&out); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out.Bytes(), want) {
		t.Fatalf("got %q want %q", out.Bytes(), want)
	}
}
