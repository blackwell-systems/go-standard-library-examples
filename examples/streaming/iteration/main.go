package main

import (
	"bytes"
	"fmt"
	"io"
	"iter"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/streaming/records"
)

// tag::tracked-source[]
type source struct {
	*bytes.Reader
	w io.Writer
}

func (s source) Close() error {
	fmt.Fprintf(s.w, "closed, %d unread\n", s.Len())
	return nil
}

// end::tracked-source[]

func run(w io.Writer) error {
	data, err := records.Encode("oak")
	if err != nil {
		return err
	}
	// tag::range-stop[]
	data = append(data, 0) // the first byte of a cut header
	seq := records.Sequence(func() (io.ReadCloser, error) {
		return source{bytes.NewReader(data), w}, nil
	}, 3)

	for p, err := range seq {
		fmt.Fprintf(w, "range: %q %v\n", p, err)
		break
	}
	// end::range-stop[]
	// tag::pull-stop[]
	next, stop := iter.Pull2(seq)
	defer stop()
	p, err, ok := next()
	fmt.Fprintf(w, "pull: %q %v %t\n", p, err, ok)
	stop()
	_, _, ok = next()
	fmt.Fprintln(w, "after stop:", ok)
	// end::pull-stop[]
	// tag::range-all[]
	for p, err := range seq {
		fmt.Fprintf(w, "all: %q %v\n", p, err)
	}
	// end::range-all[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
