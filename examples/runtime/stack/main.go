package main

import (
	"fmt"
	"io"
	"os"
	"path"
	"runtime"
)

// tag::frames[]
func callers() []string {
	pcs := make([]uintptr, 32)
	// Skip Callers itself and this function.
	n := runtime.Callers(2, pcs)
	if n == 0 {
		return nil
	}
	frames := runtime.CallersFrames(pcs[:n])
	var names []string
	for {
		frame, more := frames.Next()
		names = append(names, frame.Function)
		if !more {
			return names
		}
	}
}

func parse() []string { return callers() }
func load() []string  { return parse() }

// end::frames[]

func run(w io.Writer) error {
	// tag::show[]
	for _, name := range load()[:2] {
		fmt.Fprintln(w, "called from", path.Ext(name)[1:])
	}
	_, file, _, ok := runtime.Caller(0)
	fmt.Fprintln(w, "this file:", path.Base(file), ok)

	buf := make([]byte, 9)
	n := runtime.Stack(buf, false)
	fmt.Fprintf(w, "%d of %d bytes: %q\n", n, len(buf), buf[:n])
	// end::show[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
