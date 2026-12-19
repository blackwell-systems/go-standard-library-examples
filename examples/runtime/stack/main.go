package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
)

// tag::frames[]
func frameNames() []string {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(1, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	var names []string
	if n == 0 {
		return names
	}
	for {
		f, more := frames.Next()
		names = append(names, f.Function)
		if !more {
			break
		}
	}
	return names
}

// end::frames[]
func observed() (frame, caller, stack bool) {
	for _, name := range frameNames() {
		if strings.HasSuffix(name, ".frameNames") {
			frame = true
		}
	}
	pc, _, line, ok := runtime.Caller(0)
	if ok {
		f := runtime.FuncForPC(pc)
		caller = f != nil && line > 0
	}
	stack = bytes.Contains(debug.Stack(), []byte(".observed("))
	return
}
func run(w io.Writer) error {
	f, c, s := observed()
	_, e := fmt.Fprintf(w, "frame=%t caller=%t stack=%t\n", f, c, s)
	return e
}
func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
