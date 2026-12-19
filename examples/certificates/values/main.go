package main

import (
	"encoding/asn1"
	"fmt"
	"io"
	"os"
)

// tag::extra-types[]
type box struct{ Width, Height, Depth int }

type area struct {
	Raw           asn1.RawContent
	Width, Height int
}

// end::extra-types[]

func run(w io.Writer) error {
	// tag::values[]
	input := []byte{0x02, 0x01, 0x07, 0x02, 0x01, 0x08}
	var n int
	rest, err := asn1.Unmarshal(input, &n)
	fmt.Fprintf(w, "int: %d, rest % x, err=%v\n", n, rest, err)

	var raw asn1.RawValue
	rest, err = asn1.Unmarshal(input, &raw)
	fmt.Fprintf(w, "RawValue: class %d, tag %d, compound %t\n",
		raw.Class, raw.Tag, raw.IsCompound)
	fmt.Fprintf(w, "  Bytes % x, FullBytes % x, rest % x, err=%v\n",
		raw.Bytes, raw.FullBytes, rest, err)

	_, err = asn1.Unmarshal([]byte{0x02, 0x02, 0x07}, &n)
	fmt.Fprintf(w, "truncated integer: %T\n", err)
	var s string
	_, err = asn1.Unmarshal(input, &s)
	fmt.Fprintf(w, "integer into a string: %T\n", err)
	// end::values[]

	// tag::extra[]
	der, err := asn1.Marshal(box{Width: 4, Height: 3, Depth: 2})
	if err != nil {
		return err
	}
	var a area
	rest, err = asn1.Unmarshal(der, &a)
	fmt.Fprintf(w, "area %dx%d, %d bytes left, err=%v\n",
		a.Width, a.Height, len(rest), err)

	a.Width = 5
	again, err := asn1.Marshal(a)
	fmt.Fprintf(w, "before % x\nafter  % x, err=%v\n",
		der, again, err)
	// end::extra[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
