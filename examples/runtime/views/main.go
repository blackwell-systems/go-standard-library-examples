package main

import (
	"fmt"
	"io"
	"os"
	"unsafe"
)

// tag::layout[]
type spread struct {
	kind  byte
	count uint32
	tail  byte
}

type packed struct {
	count uint32
	kind  byte
	tail  byte
}

func layout(w io.Writer) {
	var s spread
	fmt.Fprintf(w, "spread: size=%d offsets=%d,%d,%d\n",
		unsafe.Sizeof(s), unsafe.Offsetof(s.kind),
		unsafe.Offsetof(s.count), unsafe.Offsetof(s.tail))
	var p packed
	fmt.Fprintf(w, "packed: size=%d offsets=%d,%d,%d\n",
		unsafe.Sizeof(p), unsafe.Offsetof(p.count),
		unsafe.Offsetof(p.kind), unsafe.Offsetof(p.tail))
	fmt.Fprintf(w, "alignment of count=%d\n", unsafe.Alignof(s.count))
}

// end::layout[]

// tag::view[]
func view(w io.Writer) {
	a := [4]byte{'o', 'a', 'k', '!'}
	// Offset 1 and length 2 stay inside a, which middle keeps alive.
	p := (*byte)(unsafe.Add(unsafe.Pointer(&a[0]), 1))
	middle := unsafe.Slice(p, 2)
	middle[0] = 'O'
	fmt.Fprintf(w, "view=%q length=%d capacity=%d\n",
		middle, len(middle), cap(middle))
	fmt.Fprintf(w, "array=%q\n", a)
}

// end::view[]

// tag::text[]
func frozenText(input []byte) string {
	owned := append([]byte(nil), input...)
	// No other reference to owned exists, so nothing can modify it.
	return unsafe.String(unsafe.SliceData(owned), len(owned))
}

// end::text[]

func run(w io.Writer) error {
	layout(w)
	view(w)
	// tag::freeze[]
	input := []byte("leaf")
	text := frozenText(input)
	input[0] = 'L'
	fmt.Fprintf(w, "input=%q text=%q\n", input, text)
	// end::freeze[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
