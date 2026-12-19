package main

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
)

type reading uint8

// tag::representation[]
func (v reading) GobEncode() ([]byte, error) {
	if v > 100 {
		return nil, errors.New("reading out of range")
	}
	return []byte{1, byte(v)}, nil
}

func (v *reading) GobDecode(b []byte) error {
	if len(b) != 2 || b[0] != 1 || b[1] > 100 {
		return errors.New("invalid reading representation")
	}
	*v = reading(b[1])
	return nil
}

// end::representation[]

// tag::envelope[]
type envelope struct {
	Value any
}

func init() {
	gob.RegisterName("catalog/reading/v1", reading(0))
}

// end::envelope[]

func run(w io.Writer) error {
	// tag::envelope-use[]
	var b bytes.Buffer
	e := gob.NewEncoder(&b)
	if err := e.Encode(envelope{Value: reading(42)}); err != nil {
		return err
	}
	var out envelope
	if err := gob.NewDecoder(&b).Decode(&out); err != nil {
		return err
	}
	v, ok := out.Value.(reading)
	if !ok {
		return errors.New("unexpected dynamic type")
	}
	fmt.Fprintf(w, "reading: %d\n", v)
	// end::envelope-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
