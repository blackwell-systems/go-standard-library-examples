package main

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::whole-document[]
func readDocument(r io.Reader) (int, error) {
	var v int
	if err := jsonv2.UnmarshalRead(r, &v); err != nil {
		return 0, err
	}
	return v, nil
}

// end::whole-document[]

// tag::next-values[]
func readSequence(r io.Reader) ([]int, error) {
	dec := jsontext.NewDecoder(r)
	var values []int
	for {
		var v int
		err := jsonv2.UnmarshalDecode(dec, &v)
		if errors.Is(err, io.EOF) {
			return values, nil
		}
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
}

// end::next-values[]

func run(w io.Writer) error {
	// tag::write-both[]
	var single strings.Builder
	if err := jsonv2.MarshalWrite(&single, 1); err != nil {
		return err
	}
	var stream strings.Builder
	enc := jsontext.NewEncoder(&stream)
	for _, v := range []int{1, 2} {
		if err := jsonv2.MarshalEncode(enc, v); err != nil {
			return err
		}
	}
	// end::write-both[]
	values, err := readSequence(strings.NewReader(stream.String()))
	if err != nil {
		return err
	}
	_, wholeErr := readDocument(strings.NewReader(stream.String()))
	_, err = fmt.Fprintf(w, "single=%q sequence=%q\nvalues=%v whole rejects=%t\n",
		single.String(), stream.String(), values, wholeErr != nil)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
