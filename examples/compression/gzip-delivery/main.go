package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
)

func expand(encoded []byte) ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(encoded))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

// tag::layered-delivery[]
func run(out io.Writer) error {
	var dst bytes.Buffer
	outer := bufio.NewWriter(&dst)
	w := gzip.NewWriter(outer)
	write := func(s string) func() error {
		return func() error {
			_, err := io.WriteString(w, s)
			return err
		}
	}
	for _, step := range []struct {
		name string
		do   func() error
	}{
		{"write cedar", write("cedar")},
		{"flush gzip", w.Flush},
		{"flush outer", outer.Flush},
		{"write maple", write(" maple")},
		{"close gzip", w.Close},
		{"flush outer", outer.Flush},
	} {
		if err := step.do(); err != nil {
			return err
		}
		data, err := expand(dst.Bytes())
		fmt.Fprintf(out, "%-12s %q, %v\n", step.name, data, err)
	}
	return nil
}

// end::layered-delivery[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
