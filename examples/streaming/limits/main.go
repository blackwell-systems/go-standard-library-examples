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
	// tag::strict-compare[]
	source := func() io.Reader {
		return iotest.DataErrReader(io.MultiReader(
			bytes.NewReader([]byte("oak")),
			iotest.ErrReader(errors.New("checksum mismatch"))))
	}
	p := make([]byte, 3)
	n, err := io.ReadFull(source(), p)
	fmt.Fprintln(w, "ReadFull:", n, err)
	n, err = records.Fill(source(), p)
	fmt.Fprintln(w, "Fill:", n, err)
	// end::strict-compare[]
	// tag::record-cases[]
	data, err := records.Encode("oak", "", "elm")
	if err != nil {
		return err
	}
	for _, c := range []struct {
		name      string
		data      []byte
		maxBytes  int
		maxRecord uint16
	}{
		{"complete", data, 12, 3},
		{"cut header", data[:8], 12, 3},
		{"cut body", data[:10], 12, 3},
		{"extra byte", append(data, 0), 12, 3},
		{"long record", data, 12, 2},
	} {
		got, err := records.Collect(bytes.NewReader(c.data),
			c.maxBytes, c.maxRecord)
		fmt.Fprintf(w, "%s: %q %v\n", c.name, got, err)
	}
	// end::record-cases[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
