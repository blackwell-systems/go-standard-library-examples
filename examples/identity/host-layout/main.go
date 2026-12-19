package main

import (
	"fmt"
	"io"
	"os"
	"structs"
	"unsafe"
)

// tag::host-marker[]
type point struct {
	_ structs.HostLayout
	A byte
	B uint64
}

type payload struct {
	A byte
	B uint64
}

type outer struct {
	_ structs.HostLayout
	P payload
}

type unmarkedOuter struct {
	Prefix byte
	P      point
}

// end::host-marker[]

type marker structs.HostLayout

type derived struct {
	_ marker
	A byte
	B uint64
}

// tag::layout-observation[]
func layout() (size, align, offset uintptr) {
	var p point
	return unsafe.Sizeof(p), unsafe.Alignof(p), unsafe.Offsetof(p.B)
}

// end::layout-observation[]

func run(w io.Writer) error {
	size, align, offset := layout()
	_, err := fmt.Fprintf(w, "ordered=%t aligned=%t\n",
		offset >= 1 && size >= offset+8,
		align > 0 && size%align == 0)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
