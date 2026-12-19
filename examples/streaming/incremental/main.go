package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"testing/iotest"

	"github.com/blackwell-systems/go-standard-library-examples/examples/streaming/records"
)

func run(w io.Writer) error {
	data, err := records.Encode("oak", "elm")
	if err != nil {
		return err
	}
	// tag::cut-source[]
	source := func() io.Reader {
		return io.MultiReader(bytes.NewReader(data[:8]),
			iotest.ErrReader(errors.New("connection lost")))
	}
	err = records.Consume(source(), 100, 3, func(p []byte) error {
		fmt.Fprintf(w, "accepted %q\n", p)
		return nil
	})
	fmt.Fprintln(w, "incremental:", err)

	list, err := records.Collect(source(), 100, 3)
	fmt.Fprintf(w, "collected %q: %v\n", list, err)
	// end::cut-source[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
