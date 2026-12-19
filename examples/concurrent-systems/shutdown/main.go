package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/blackwell-systems/go-standard-library-examples/examples/concurrent-systems/admission/pool"
)

func drain(w io.Writer) {
	// tag::drain[]
	p := pool.New(1, 1)
	started, release := make(chan struct{}), make(chan struct{})
	var ran []string // appended to by the only worker
	p.TrySubmit(func(context.Context) {
		close(started)
		<-release
		ran = append(ran, "A")
	})
	<-started
	b := func(context.Context) { ran = append(ran, "B") }
	p.TrySubmit(b)

	refused := make(chan error)
	go func() {
		refused <- p.Submit(context.Background(), b)
	}()
	p.Stop()
	fmt.Fprintln(w, "waiting caller:", <-refused)
	close(release)
	fmt.Fprintln(w, "in time:", p.Shutdown(context.Background()))
	fmt.Fprintln(w, "ran:", ran)
	// end::drain[]
}

func limited(w io.Writer) {
	// tag::limited[]
	p := pool.New(1, 1)
	started := make(chan struct{})
	var events []string // appended to by the only worker
	p.TrySubmit(func(ctx context.Context) {
		close(started)
		<-ctx.Done()
		events = append(events, "A canceled", "A returned its units")
	})
	<-started
	p.TrySubmit(func(ctx context.Context) {
		if err := ctx.Err(); err != nil {
			events = append(events, "B not begun: "+err.Error())
			return
		}
		events = append(events, "B done")
	})

	ctx, cancel := context.WithTimeout(context.Background(),
		10*time.Millisecond)
	defer cancel()
	fmt.Fprintln(w, "in time:", p.Shutdown(ctx))
	for _, e := range events {
		fmt.Fprintln(w, " ", e)
	}
	// end::limited[]
}

func run(w io.Writer) error {
	drain(w)
	limited(w)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
