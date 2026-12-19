package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/textproto"
	"os"
	"strings"
)

func run(w io.Writer) error {
	// tag::dot-write[]
	var wire bytes.Buffer
	d := textproto.NewWriter(bufio.NewWriter(&wire)).DotWriter()
	if _, err := io.WriteString(d, ".oak\nend\n"); err != nil {
		return err
	}
	if err := d.Close(); err != nil {
		return err
	}
	fmt.Fprintf(w, "wire: %q\n", wire.String())
	// end::dot-write[]

	// tag::dot-read[]
	for _, input := range []string{
		wire.String() + "250 next\r\n",
		"oak\r\n",
	} {
		r := textproto.NewReader(
			bufio.NewReader(strings.NewReader(input)))
		text, err := r.ReadDotBytes()
		fmt.Fprintf(w, "text: %q err: %v\n", text, err)
		if err == nil {
			next, err := r.ReadLine()
			fmt.Fprintf(w, "then: %q err: %v\n", next, err)
		}
	}
	// end::dot-read[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
