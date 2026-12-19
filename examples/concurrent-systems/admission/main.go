package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/blackwell-systems/go-standard-library-examples/examples/concurrent-systems/admission/pool"
)

func run(w io.Writer) error {
	// tag::saturate[]
	p := pool.New(1, 1)
	started, release := make(chan struct{}), make(chan struct{})
	var ran []string // appended to by the only worker
	named := func(name string) pool.Task {
		return func(context.Context) { ran = append(ran, name) }
	}

	p.TrySubmit(func(context.Context) {
		close(started)
		<-release
		ran = append(ran, "A")
	})
	<-started // A occupies the worker
	fmt.Fprintln(w, "B:", p.TrySubmit(named("B")))
	fmt.Fprintln(w, "C:", p.TrySubmit(named("C")))
	// end::saturate[]

	// tag::wait[]
	ctx, cancel := context.WithTimeout(context.Background(),
		10*time.Millisecond)
	defer cancel()
	fmt.Fprintln(w, "D:", p.Submit(ctx, named("D")))

	admitted := make(chan error)
	go func() {
		admitted <- p.Submit(context.Background(), named("E"))
	}()
	close(release) // A can finish, and the worker takes B
	fmt.Fprintln(w, "E:", <-admitted)

	p.Shutdown(context.Background())
	fmt.Fprintln(w, "F:", p.TrySubmit(named("F")))
	fmt.Fprintln(w, "ran:", ran)
	// end::wait[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
