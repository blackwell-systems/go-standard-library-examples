package main

import (
	"bytes"
	"os"
	"testing"
	"unsafe"
)

func TestLayout(t *testing.T) {
	var s spread
	if unsafe.Offsetof(s.count)%unsafe.Alignof(s.count) != 0 {
		t.Fatal("unaligned count")
	}
	if unsafe.Offsetof(s.tail)+unsafe.Sizeof(s.tail) > unsafe.Sizeof(s) {
		t.Fatal("field outside struct")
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
