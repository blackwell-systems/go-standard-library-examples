package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::write-values[]
func writeValues(w io.Writer, values ...int) error {
	enc := json.NewEncoder(w)
	for _, v := range values {
		if err := enc.Encode(v); err != nil {
			return err
		}
	}
	return nil
}

// end::write-values[]

// tag::read-values[]
func readValues(r io.Reader) ([]int, error) {
	dec := json.NewDecoder(r)
	var values []int
	for {
		var v int
		err := dec.Decode(&v)
		if errors.Is(err, io.EOF) {
			return values, nil
		}
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
}

// end::read-values[]

func run(w io.Writer) error {
	var stream strings.Builder
	if err := writeValues(&stream, 1, 2); err != nil {
		return err
	}
	values, err := readValues(strings.NewReader(stream.String()))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "wire=%q values=%v\n", stream.String(), values)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
