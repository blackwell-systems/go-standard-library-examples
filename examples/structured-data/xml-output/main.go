package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
)

// tag::output[]
func writeElement(w io.Writer, value string) error {
	e := xml.NewEncoder(w)
	start := xml.StartElement{Name: xml.Name{Local: "note"}}
	if err := e.EncodeToken(start); err != nil {
		return err
	}
	if err := e.EncodeToken(xml.CharData(value)); err != nil {
		return err
	}
	if err := e.EncodeToken(start.End()); err != nil {
		return err
	}
	return e.Close()
}

// end::output[]

func run(w io.Writer) error {
	if err := writeElement(w, "a < b & c"); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
