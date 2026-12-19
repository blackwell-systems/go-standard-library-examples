package main

import (
	"bufio"
	"fmt"
	"io"
	"net/textproto"
	"os"
	"strings"
)

func run(w io.Writer) error {
	// tag::fields[]
	const input = "x-tag: oak\r\nX-TAG: elm\r\n" +
		"X-Long: first\r\n second\r\n\r\nbody"
	r := textproto.NewReader(
		bufio.NewReader(strings.NewReader(input)))
	h, err := r.ReadMIMEHeader()
	if err != nil {
		return err
	}
	body, err := io.ReadAll(r.R)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "first=%s all=%v long=%q body=%s\n",
		h.Get("x-tag"), h.Values("x-tag"), h.Get("x-long"), body)
	// end::fields[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
