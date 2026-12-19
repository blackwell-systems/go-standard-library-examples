package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/streaming/ordered"
)

func run(w io.Writer) error {
	// tag::window-work[]
	gate := make(chan struct{})
	work := func(ctx context.Context, j ordered.Job) (string, error) {
		if j.Seq == 0 {
			select {
			case <-gate:
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
		return j.Value, nil
	}
	// end::window-work[]
	// tag::window-run[]
	opened := false
	observe := func(s ordered.Snapshot) {
		full := ordered.Snapshot{Admitted: 2, Pending: 1}
		if s == full && !opened {
			fmt.Fprintf(w, "full window: %+v\n", s)
			opened = true
			close(gate)
		}
		if s.Emitted == 4 {
			fmt.Fprintf(w, "finished: %+v\n", s)
		}
	}
	publish := func(v string) error {
		fmt.Fprintln(w, "published", v)
		return nil
	}
	return ordered.Run(context.Background(),
		[]string{"a", "b", "c", "d"}, 2, 2, 1,
		work, publish, observe)
	// end::window-run[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
