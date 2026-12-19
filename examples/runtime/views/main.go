package main

import (
	"fmt"
	"io"
	"os"
	"unsafe"
)

type record struct {
	kind  byte
	count uint32
	tail  byte
}

// tag::layout[]
func layout() bool {
	var r record
	aligned := unsafe.Offsetof(r.count)%unsafe.Alignof(r.count) == 0
	end := unsafe.Offsetof(r.tail) + unsafe.Sizeof(r.tail)
	return aligned && end <= unsafe.Sizeof(r)
}

// end::layout[]

// tag::view[]
func view() [4]byte {
	a := [4]byte{'o', 'a', 'k', '!'}
	p := unsafe.Add(unsafe.Pointer(&a[0]), 1)
	middle := unsafe.Slice((*byte)(p), 2)
	middle[0] = 'O'
	return a
}

// end::view[]

// tag::text[]
func frozenText(input []byte) string {
	owned := append([]byte(nil), input...)
	return unsafe.String(unsafe.SliceData(owned), len(owned))
}

// end::text[]

func run(w io.Writer) error {
	a := view()
	_, err := fmt.Fprintf(w, "layout-valid=%t\narray=%q\ntext=%q\n", layout(), a, frozenText([]byte("leaf")))
	return err
}
func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
