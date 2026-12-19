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

func run(w io.Writer) error {
	// tag::layout-observation[]
	var p point
	fmt.Fprintf(w, "point:   size=%d align=%d B at %d\n",
		unsafe.Sizeof(p), unsafe.Alignof(p), unsafe.Offsetof(p.B))
	var q payload
	fmt.Fprintf(w, "payload: size=%d align=%d B at %d\n",
		unsafe.Sizeof(q), unsafe.Alignof(q), unsafe.Offsetof(q.B))
	// end::layout-observation[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
