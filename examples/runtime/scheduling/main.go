package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
)

// tag::parallelism[]
func parallelism(w io.Writer) {
	previous := runtime.GOMAXPROCS(1)
	before := runtime.NumGoroutine()

	release := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { <-release })
	}
	fmt.Fprintf(w, "limit=%d additional goroutines=%d\n",
		runtime.GOMAXPROCS(0), runtime.NumGoroutine()-before)
	close(release)
	wg.Wait()

	runtime.GOMAXPROCS(previous)
	fmt.Fprintf(w, "previous number restored=%t\n",
		runtime.GOMAXPROCS(0) == previous)
}

// end::parallelism[]

// tag::join[]
func requireName(name string) {
	if name == "" {
		runtime.Goexit()
	}
}

func join(w io.Writer) {
	var events []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			r := fmt.Sprintf("recover=%v", recover())
			events = append(events, r)
		}()
		events = append(events, "started")
		requireName("")
		events = append(events, "name accepted")
	}()
	<-done
	fmt.Fprintf(w, "worker events=%q\n", events)
}

// end::join[]

func run(w io.Writer) error {
	parallelism(w)
	join(w)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
