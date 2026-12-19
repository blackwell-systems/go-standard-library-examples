package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime/pprof"
)

// tag::cpu-collection[]
// profileCPU returns a complete CPU profile of work.
func profileCPU(work func()) ([]byte, error) {
	var staged bytes.Buffer
	if err := pprof.StartCPUProfile(&staged); err != nil {
		return nil, err
	}
	func() {
		defer pprof.StopCPUProfile()
		work()
	}()
	return staged.Bytes(), nil
}

// end::cpu-collection[]

func run(w io.Writer) error {
	// tag::cpu-use[]
	data, err := profileCPU(func() {
		_, err := profileCPU(func() {})
		fmt.Fprintln(w, "nested collection:", err)
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "profile collected:", len(data) > 0)
	// end::cpu-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
