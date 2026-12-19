package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// tag::rewrite[]
func declared(a xml.Attr) bool {
	return a.Name.Space == "xmlns" ||
		a.Name == xml.Name{Local: "xmlns"}
}

func copyTokens(w io.Writer, r io.Reader, fix bool) error {
	d, e := xml.NewDecoder(r), xml.NewEncoder(w)
	for {
		t, err := d.Token()
		if err == io.EOF {
			return e.Close()
		}
		if err != nil {
			return err
		}
		if start, ok := t.(xml.StartElement); ok && fix {
			start.Attr = slices.DeleteFunc(start.Attr, declared)
			if start.Name.Space == "" {
				start.Attr = append(start.Attr,
					xml.Attr{Name: xml.Name{Local: "xmlns"}})
			}
			t = start
		}
		if err := e.EncodeToken(t); err != nil {
			return err
		}
	}
}

// end::rewrite[]

func run(w io.Writer) error {
	// tag::rewrite-use[]
	const input = `<a xmlns="urn:a"><b xmlns=""/></a>`
	for _, fix := range []bool{false, true} {
		err := copyTokens(w, strings.NewReader(input), fix)
		if err != nil {
			return err
		}
		fmt.Fprintln(w)
	}
	// end::rewrite-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
