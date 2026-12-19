package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
)

// tag::receiver[]
type grade int

func (g *grade) MarshalXML(
	e *xml.Encoder, start xml.StartElement,
) error {
	return e.EncodeElement(fmt.Sprintf("G%d", int(*g)), start)
}

type report struct {
	XMLName xml.Name `xml:"report"`
	Grade   grade    `xml:"grade"`
}

// end::receiver[]

func run(w io.Writer) error {
	// tag::receiver-use[]
	r := report{Grade: 3}
	for _, v := range []any{r, &r} {
		b, err := xml.Marshal(v)
		fmt.Fprintf(w, "%T: %s %v\n", v, b, err)
	}
	// end::receiver-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
