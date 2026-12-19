package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
)

// tag::shipment[]
type shipment struct {
	XMLName xml.Name `xml:"shipment"`
	ID      int      `xml:"id,attr"`
	Weight  *float64 `xml:"weight"`
	Count   int      `xml:"count,omitempty"`
	Pallets int      `xml:"pallets"`
	Tags    []string `xml:"tags>tag"`
}

func writeShipment(w io.Writer, s shipment) error {
	b, err := xml.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s%s\n", xml.Header, b)
	return err
}

// end::shipment[]

func run(w io.Writer) error {
	// tag::shipment-use[]
	return writeShipment(w, shipment{
		ID:   7,
		Tags: []string{"fragile", "north & east"},
	})
	// end::shipment-use[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
