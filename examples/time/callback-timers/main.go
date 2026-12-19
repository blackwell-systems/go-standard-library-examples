package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

// tag::callback-completion[]
// schedule is one-shot: do not Reset the returned timer.
// If Stop succeeds before work starts, done will not close.
func schedule(d time.Duration, work func()) (
	*time.Timer, <-chan struct{}) {
	done := make(chan struct{})
	timer := time.AfterFunc(d, func() {
		defer close(done)
		work()
	})
	return timer, done
}

// end::callback-completion[]

func run(w io.Writer) error {
	// tag::callback-use[]
	result := 0
	timer, done := schedule(0, func() { result = 42 })
	<-done
	fmt.Fprintln(w, "channel is nil:", timer.C == nil, "result:", result)
	// end::callback-use[]

	// tag::callback-overlap[]
	started := make(chan struct{})
	release := make(chan struct{})
	finished := make(chan struct{})
	timer = time.AfterFunc(0, func() {
		started <- struct{}{}
		<-release
		finished <- struct{}{}
	})
	<-started
	fmt.Fprintln(w, "Stop:", timer.Stop(), "Reset:", timer.Reset(0))
	<-started
	fmt.Fprintln(w, "two callbacks are running")
	close(release)
	<-finished
	<-finished
	// end::callback-overlap[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
