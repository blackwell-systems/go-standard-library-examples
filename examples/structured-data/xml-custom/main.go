package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
)

type level int

// tag::custom[]
func (v *level) UnmarshalXML(
	d *xml.Decoder, start xml.StartElement,
) error {
	var n int
	if err := d.DecodeElement(&n, &start); err != nil {
		return err
	}
	if n < 1 || n > 5 {
		return errors.New("level outside 1..5")
	}
	*v = level(n)
	return nil
}

func (v level) MarshalXML(
	e *xml.Encoder, start xml.StartElement,
) error {
	if v < 1 || v > 5 {
		return errors.New("level outside 1..5")
	}
	return e.EncodeElement(int(v), start)
}

// end::custom[]

func run(w io.Writer) error {
	v := level(2)
	err := xml.Unmarshal([]byte("<level>8</level>"), &v)
	if err == nil {
		return errors.New("invalid level accepted")
	}
	if _, err := fmt.Fprintf(w, "retained: %d\n", v); err != nil {
		return err
	}
	if err := xml.Unmarshal([]byte("<level>4</level>"), &v); err != nil {
		return err
	}
	b, err := xml.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(b))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
