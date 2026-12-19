package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::close[]
	var b bytes.Buffer
	e := xml.NewEncoder(&b)
	start := xml.StartElement{Name: xml.Name{Local: "note"}}
	if err := e.EncodeToken(start); err != nil {
		return err
	}
	if err := e.EncodeToken(xml.CharData("open")); err != nil {
		return err
	}
	fmt.Fprintf(w, "before Close: %q\n", b.String())
	fmt.Fprintf(w, "first Close: %v\n", e.Close())
	fmt.Fprintf(w, "destination: %q\n", b.String())
	fmt.Fprintf(w, "second Close: %v\n", e.Close())
	// end::close[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
