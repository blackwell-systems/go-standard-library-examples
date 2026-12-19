package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"
)

const input = "<catalog xmlns=\"urn:catalog\" xmlns:p=\"urn:price\">" +
	"<p:item id=\"7\" p:unit=\"kg\">north</p:item></catalog>"

// tag::tokens[]
func visit(d *xml.Decoder, w io.Writer) error {
	for {
		t, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if start, ok := t.(xml.StartElement); ok {
			_, err := fmt.Fprintf(w, "{%s}%s\n",
				start.Name.Space, start.Name.Local)
			if err != nil {
				return err
			}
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
