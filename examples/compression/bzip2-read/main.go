package main

import (
	"bytes"
	"compress/bzip2"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

// Original sample: bzip2 1.0.8 -9c; see sample provenance in the plan.
const sampleHex = "425a6839314159265359ce7527d5000008c980001000822e219e002000228da4c9" +
	"b53d0400002c11f308aa7fda7526c4e0bb9229c2848673a93ea8"

// tag::bzip2-read[]
func expand(src io.Reader, dst io.Writer) error {
	r := bzip2.NewReader(src)
	_, err := io.Copy(dst, r)
	return err
}

// end::bzip2-read[]

func run(out io.Writer) error {
	data, err := hex.DecodeString(sampleHex)
	if err != nil {
		return err
	}
	var staged bytes.Buffer
	if err := expand(bytes.NewReader(data), &staged); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "restored=%q\n", staged.String())
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
