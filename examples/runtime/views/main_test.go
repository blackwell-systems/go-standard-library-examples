package main

import (
	"bytes"
	"os"
	"testing"
	"unsafe"
)

func TestLayout(t *testing.T) {
	if !layout() {
		t.Fatal("layout")
	}
}
func TestView(t *testing.T) {
	if view() != [4]byte{'o', 'O', 'k', '!'} {
		t.Fatal("alias")
	}
}
func TestSliceData(t *testing.T) {
	var nilSlice []byte
	if unsafe.SliceData(nilSlice) != nil || unsafe.Slice((*byte)(nil), 0) != nil {
		t.Fatal("nil slice")
	}
	a := make([]byte, 0, 2)
	p := unsafe.SliceData(a)
	if p != &a[:1][0] {
		t.Fatal("capacity")
	}
	b := make([]byte, 0)
	if unsafe.SliceData(b) == nil {
		t.Fatal("non-nil empty")
	}
}
func TestString(t *testing.T) {
	if frozenText(nil) != "" || frozenText([]byte("a\x00b")) != "a\x00b" || unsafe.String(nil, 0) != "" {
		t.Fatal("string view")
	}
}
func TestFrozenOwnership(t *testing.T) {
	input := []byte("oak")
	s := frozenText(input)
	input[0] = 'x'
	if s != "oak" || *unsafe.StringData(s) != 'o' {
		t.Fatal("ownership")
	}
}
func TestGolden(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	w, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), w) {
		t.Fatalf("got %q want %q", b.Bytes(), w)
	}
}
