package main

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"os"
)

// tag::fields[]
type Fields struct {
	Name    string `json:"label"`
	Zero    int    `json:"zero,omitempty"`
	Omit    int    `json:"omit,omitzero"`
	Number  int    `json:"n,string"`
	Ignored string `json:"-"`
	private string
}

// end::fields[]

// tag::compare[]
func compare(v Fields) ([]byte, []byte, error) {
	old, err := json.Marshal(v)
	if err != nil {
		return nil, nil, err
	}
	current, err := jsonv2.Marshal(v)
	if err != nil {
		return nil, nil, err
	}
	return old, current, nil
}

// end::compare[]

func run(w io.Writer) error {
	old, current, err := compare(Fields{Name: "go", Number: 7})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "v1=%s\nv2=%s\n", old, current)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
