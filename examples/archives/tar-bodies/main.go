package main

import (
	"archive/tar"
	"fmt"
	"io"
	"os"
)

// tag::start[]
// start declares an entry of three bytes and writes body into it.
func start(w *tar.Writer, body string) error {
	h := &tar.Header{Name: "report", Mode: 0600, Size: 3}
	if err := w.WriteHeader(h); err != nil {
		return err
	}
	_, err := io.WriteString(w, body)
	return err
}

// end::start[]

func run(out io.Writer) error {
	// tag::start-use[]
	w := tar.NewWriter(io.Discard)
	fmt.Fprintln(out, "four bytes:", start(w, "oaks"))
	fmt.Fprintln(out, "one byte:", start(w, "o"))
	fmt.Fprintln(out, "next entry:", start(w, "elm"))
	_, err := io.WriteString(w, "ak")
	fmt.Fprintln(out, "two more bytes:", err)

	fmt.Fprintln(out, "one byte:", start(w, "o"))
	fmt.Fprintln(out, "close:", w.Close())
	fmt.Fprintln(out, "close again:", w.Close())
	fmt.Fprintln(out, "next entry:", start(w, "elm"))
	// end::start-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
