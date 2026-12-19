package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::select[]
func counts(d *xml.Decoder) ([]int, error) {
	root := xml.Name{Space: "urn:stock", Local: "stock"}
	item := xml.Name{Space: "urn:stock", Local: "item"}
	var list []int
	for {
		t, err := d.Token()
		if err == io.EOF {
			return list, nil
		}
		if err != nil {
			return nil, err
		}
		start, ok := t.(xml.StartElement)
		switch {
		case !ok || start.Name == root:
		case start.Name == item:
			var n int
			if err := d.DecodeElement(&n, &start); err != nil {
				return nil, err
			}
			list = append(list, n)
		default:
			if err := d.Skip(); err != nil {
				return nil, err
			}
		}
	}
}

// end::select[]

func run(w io.Writer) error {
	// tag::select-use[]
	const input = `<stock xmlns="urn:stock" xmlns:old="urn:archive">
  <old:item>5</old:item>
  <moved><item>6</item></moved>
  <item>7</item>
</stock>`
	list, err := counts(xml.NewDecoder(strings.NewReader(input)))
	fmt.Fprintln(w, list, err)
	list, err = counts(xml.NewDecoder(strings.NewReader(
		strings.TrimSuffix(input, "</stock>"))))
	fmt.Fprintln(w, list, err)
	// end::select-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
