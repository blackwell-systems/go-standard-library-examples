package main

import (
	"encoding/json/jsontext"
	"fmt"
	"io"
	"os"
)

// tag::canonical[]
func canonical(data []byte) (jsontext.Value, error) {
	v := jsontext.Value(data).Clone()
	if err := v.Canonicalize(); err != nil {
		return nil, err
	}
	return v, nil
}

// end::canonical[]

// tag::raw-integer[]
func preserveInteger(data []byte) (jsontext.Value, error) {
	v := jsontext.Value(data).Clone()
	if err := v.Canonicalize(
		jsontext.CanonicalizeRawInts(false)); err != nil {
		return nil, err
	}
	return v, nil
}

// end::raw-integer[]

func run(w io.Writer) error {
	a, err := canonical([]byte(`{"b":1.0,"a":1e2}`))
	if err != nil {
		return err
	}
	b, err := canonical([]byte("9007199254740993"))
	if err != nil {
		return err
	}
	c, err := preserveInteger([]byte("9007199254740993"))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "canonical=%s\nnumber=%s preserved=%s\n", a, b, c)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
