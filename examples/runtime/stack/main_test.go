package main

import (
	"bytes"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
)

func TestFrames(t *testing.T) {
	names := load()
	if len(names) < 2 || !strings.HasSuffix(names[0], ".parse") || !strings.HasSuffix(names[1], ".load") {
		t.Fatal(names)
	}
	if !bytes.Contains(debug.Stack(), []byte(".TestFrames(")) {
		t.Fatal("missing caller in stack")
	}
	buf := make([]byte, 1)
	if n := runtime.Stack(buf, false); n != len(buf) {
		t.Fatal(n)
	}
}

func TestFaultPolicy(t *testing.T) {
	old := debug.SetPanicOnFault(true)
	defer debug.SetPanicOnFault(old)
	if !debug.SetPanicOnFault(false) {
		t.Fatal("previous setting")
	}
	if debug.SetPanicOnFault(true) {
		t.Fatal("previous setting")
	}
}
func TestGolden(t *testing.T) {
	var b bytes.Buffer
	if e := run(&b); e != nil {
		t.Fatal(e)
	}
	w, e := os.ReadFile("stdout.txt")
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(b.Bytes(), w) {
		t.Fatalf("got %q want %q", b.Bytes(), w)
	}
}
