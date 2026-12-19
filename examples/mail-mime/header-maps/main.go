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
	// tag::partial-header[]
	r := textproto.NewReader(bufio.NewReader(strings.NewReader(
		"X-Tag: oak\r\ninvalid line\r\n\r\nbody")))
	partial, err := r.ReadMIMEHeader()
	fmt.Fprintln(w, "partial:", partial)
	fmt.Fprintln(w, "error:", err)
	// end::partial-header[]

	// tag::direct-map[]
	h := textproto.MIMEHeader{"x-tag": {"raw"}}
	h.Add("x-tag", "canonical")
	fmt.Fprintf(w, "both: %v Get=%q\n", h, h.Get("x-tag"))
	h.Del("x-tag")
	fmt.Fprintf(w, "after Del: %v Get=%q\n", h, h.Get("x-tag"))
	// end::direct-map[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
