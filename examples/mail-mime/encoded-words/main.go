package main

import (
	"fmt"
	"io"
	"mime"
	"os"
)

func run(w io.Writer) error {
	// tag::words[]
	for _, enc := range []mime.WordEncoder{
		mime.BEncoding, mime.QEncoding,
	} {
		fmt.Fprintln(w, enc.Encode("utf-8", "café menu"))
	}
	var plain mime.WordDecoder
	for _, s := range []string{
		"menu =?utf-8?q?caf=C3=A9?= =?utf-8?q?_noir?=",
		"=?utf-8?q?=XX?=",
		"=?utf8?q?caf=C3=A9?=",
	} {
		text, err := plain.DecodeHeader(s)
		fmt.Fprintf(w, "%q %v\n", text, err)
	}
	// end::words[]

	// tag::charset-policy[]
	d := mime.WordDecoder{
		CharsetReader: func(name string, r io.Reader) (io.Reader, error) {
			if name == "utf8" {
				return r, nil
			}
			return nil, fmt.Errorf("charset %q not supported", name)
		},
	}
	for _, s := range []string{
		"=?utf8?q?caf=C3=A9?=", "=?KOI8-R?q?oak?=",
	} {
		text, err := d.DecodeHeader(s)
		fmt.Fprintf(w, "%q %v\n", text, err)
	}
	// end::charset-policy[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
