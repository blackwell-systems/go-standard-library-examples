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
	result := 0
	timer, done := schedule(0, func() { result = 42 })
	<-done
	_, err := fmt.Fprintf(w, "channel nil=%t result=%d\n",
		timer.C == nil, result)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
