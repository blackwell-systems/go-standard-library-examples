package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
)

// tag::parallelism[]
func parallelism() (before, during, after int) {
	before = runtime.GOMAXPROCS(1)
	during = runtime.GOMAXPROCS(0)
	runtime.GOMAXPROCS(before)
	after = runtime.GOMAXPROCS(0)
	return
}

// end::parallelism[]

// tag::join[]
func join() (deferred, recoveredNil bool) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			deferred = true
			recoveredNil = recover() == nil
		}()
		runtime.Gosched()
		runtime.Goexit()
	}()
	<-done
	return
}

// end::join[]

func run(w io.Writer) error {
	before, during, after := parallelism()
	if before <= 0 || during != 1 || before != after {
		return fmt.Errorf("unexpected parallelism observation")
	}
	deferred, recoveredNil := join()
	_, err := fmt.Fprintf(w,
		"configured=%d restored=%t\ndeferred=%t recover-nil=%t\n",
		during, before == after, deferred, recoveredNil)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
