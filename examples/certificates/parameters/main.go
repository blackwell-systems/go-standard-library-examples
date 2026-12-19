package main

import (
	"encoding/asn1"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::parameters[]
	for _, params := range []string{
		"",
		"tag:1",
		"explicit,tag:1",
		"explicit, tag:1", // the space hides the tag number
		"optional,default:7",
	} {
		der, err := asn1.MarshalWithParams(7, params)
		fmt.Fprintf(w, "%-20q [% x] err=%v\n", params, der, err)
	}

	for _, params := range []string{"optional", "optional,default:7"} {
		n := 9
		_, err := asn1.UnmarshalWithParams(nil, &n, params)
		fmt.Fprintf(w, "absent %-20q n=%d err=%v\n", params, n, err)
	}
	// end::parameters[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
