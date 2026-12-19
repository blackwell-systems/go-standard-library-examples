package main

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::borrow-and-clone[]
func firstValue(d *jsontext.Decoder) (jsontext.Value, error) {
	v, err := d.ReadValue()
	if err != nil {
		return nil, err
	}
	return v.Clone(), nil
}

// end::borrow-and-clone[]

// tag::mixed-walk[]
func firstArrayValue(r io.Reader) (jsontext.Value, error) {
	d := jsontext.NewDecoder(r)
	tok, err := d.ReadToken()
	if err != nil {
		return nil, err
	}
	if tok.Kind() != jsontext.KindBeginArray {
		return nil, fmt.Errorf("expected array")
	}
	v, err := firstValue(d)
	if err != nil {
		return nil, err
	}
	return v, nil
}

// end::mixed-walk[]

func run(w io.Writer) error {
	// tag::stack[]
	d := jsontext.NewDecoder(strings.NewReader(`{"a/b":[1,2]}`))
	for {
		tok, err := d.ReadToken()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		text := tok.String()
		depth := d.StackDepth()
		kind, length := d.StackIndex(depth)
		fmt.Fprintf(w,
			"%-3s depth=%d inside=%v length=%d pointer=%q\n",
			text, depth, kind, length, d.StackPointer())
	}
	// end::stack[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
