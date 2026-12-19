package main

import (
	"encoding/json/jsontext"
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
	d := jsontext.NewDecoder(strings.NewReader(`{"a/b":[1,2]}`))
	for i := 0; i < 4; i++ {
		if _, err := d.ReadToken(); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "pointer=%s depth=%d\n",
		d.StackPointer(), d.StackDepth())
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
