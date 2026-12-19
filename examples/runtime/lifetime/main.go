package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"sync/atomic"
)

type resource struct{ data [64]byte }

// tag::reach[]
func reach() (byte, bool) {
	p := &resource{}
	p.data[0] = 'o'
	var called atomic.Bool
	runtime.SetFinalizer(p, func(*resource) { called.Store(true) })
	defer runtime.SetFinalizer(p, nil)
	runtime.GC()
	value := p.data[0]
	before := called.Load()
	runtime.KeepAlive(p)
	return value, before
}

// end::reach[]

// tag::pin[]
func pinned() byte {
	p := new(resource)
	var pin runtime.Pinner
	pin.Pin(p)
	defer pin.Unpin()
	p.data[0] = 'k'
	runtime.GC()
	return p.data[0]
}

// end::pin[]

func run(w io.Writer) error {
	b, called := reach()
	_, err := fmt.Fprintf(w, "reachable=%c finalizer-before-boundary=%t\npinned=%c\n", b, called, pinned())
	return err
}
func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
