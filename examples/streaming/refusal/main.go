package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/streaming/ordered"
)

func run(w io.Writer) error {
	// tag::refusal-run[]
	started := make(chan struct{})
	work := func(ctx context.Context, j ordered.Job) (string, error) {
		if j.Seq == 1 {
			close(started)
			<-ctx.Done()
			fmt.Fprintln(w, "second worker stopped:", ctx.Err())
			return "", ctx.Err()
		}
		<-started
		return j.Value, nil
	}
	publish := func(v string) error {
		fmt.Fprintln(w, "received", v)
		return errors.New("destination refused")
	}
	err := ordered.Run(context.Background(),
		[]string{"a", "b", "c"}, 2, 2, 1,
		work, publish, func(ordered.Snapshot) {})
	fmt.Fprintln(w, "returned:", err)
	// end::refusal-run[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
