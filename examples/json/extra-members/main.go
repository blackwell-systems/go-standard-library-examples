package main

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::extra-types[]
type closed struct {
	ID int `json:"id"`
}

type extensible struct {
	ID    int            `json:"id"`
	Extra jsontext.Value `json:",embed"`
}

// end::extra-types[]

func run(w io.Writer) error {
	// tag::extra-members[]
	data := []byte(`{"id":1,"note":"x"}`)
	reject := jsonv2.RejectUnknownMembers(true)
	var c closed
	err := jsonv2.Unmarshal(data, &c, reject)
	fmt.Fprintln(w, "closed rejects:",
		errors.Is(err, jsonv2.ErrUnknownName))

	var e extensible
	if err := jsonv2.Unmarshal(data, &e, reject); err != nil {
		return err
	}
	out, err := jsonv2.Marshal(e)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "extra: %s\nmarshaled: %s\n", e.Extra, out)
	// end::extra-members[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
