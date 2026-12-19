package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"
)

const input = "<r xmlns=\"urn:a\" xmlns:p=\"urn:b\" id=\"7\" p:id=\"8\">" +
	"<p:x xmlns:p=\"urn:c\"/><p:y/></r>"

// tag::tokens[]
func expanded(n xml.Name) string {
	return "{" + n.Space + "}" + n.Local
}

func visit(d *xml.Decoder, w io.Writer) error {
	for {
		t, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		start, ok := t.(xml.StartElement)
		if !ok {
			continue
		}
		line := expanded(start.Name)
		for _, a := range start.Attr {
			line += " " + expanded(a.Name)
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
}

// end::tokens[]

func run(w io.Writer) error {
	return visit(xml.NewDecoder(strings.NewReader(input)), w)
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
