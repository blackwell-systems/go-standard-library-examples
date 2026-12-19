package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
)

const input = "<record id=\"7\"><meta><label>north</label></meta>" +
	"<note>open</note></record>"

// tag::fields[]
type record struct {
	XMLName xml.Name `xml:"record"`
	ID      int      `xml:"id,attr"`
	Label   string   `xml:"meta>label"`
	Note    string   `xml:"note"`
}

func decode(data []byte) (record, error) {
	var r record
	if err := xml.Unmarshal(data, &r); err != nil {
		return record{}, err
	}
	return r, nil
}

// end::fields[]

func run(w io.Writer) error {
	r, err := decode([]byte(input))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s %d %q %q\n", r.XMLName.Local,
		r.ID, r.Label, r.Note)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
