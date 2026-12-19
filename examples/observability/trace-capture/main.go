package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"runtime/trace"
)

// tag::traced-work[]
func annotated() int {
	ctx, task := trace.NewTask(context.Background(), "book-record")
	defer task.End()
	result := make(chan int, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		trace.WithRegion(ctx, "book-transform", func() {
			defer trace.StartRegion(ctx, "book-inner").End()
			trace.Log(ctx, "book-stage", "transformed")
			result <- 3
		})
	}()
	n := <-result
	<-done
	return n
}

// end::traced-work[]

// tag::trace-lifecycle[]
// capture returns a complete execution trace of work.
func capture(work func()) ([]byte, error) {
	var staged bytes.Buffer
	if err := trace.Start(&staged); err != nil {
		return nil, err
	}
	func() {
		defer trace.Stop()
		work()
	}()
	return staged.Bytes(), nil
}

// end::trace-lifecycle[]

var output string // optional file for the trace

func run(w io.Writer) error {
	// tag::trace-use[]
	data, err := capture(func() {
		_, err := capture(func() {})
		fmt.Fprintln(w, "nested collection:", err)
		fmt.Fprintln(w, "result:", annotated())
	})
	if err != nil {
		return err
	}
	if output != "" {
		return os.WriteFile(output, data, 0o600)
	}
	// end::trace-use[]
	return nil
}

func main() {
	if len(os.Args) == 2 {
		output = os.Args[1]
	}
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
