package main

import (
	"encoding/json/jsontext"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::write-array[]
func writeArray(w io.Writer) error {
	e := jsontext.NewEncoder(w)
	for _, tok := range []jsontext.Token{
		jsontext.BeginArray,
		jsontext.String("go"),
		jsontext.Int(7),
		jsontext.EndArray,
	} {
		if err := e.WriteToken(tok); err != nil {
			return err
		}
	}
	return nil
}

// end::write-array[]

// tag::write-value[]
func writeRaw(w io.Writer, v jsontext.Value) error {
	e := jsontext.NewEncoder(w)
	return e.WriteValue(v)
}

// end::write-value[]

func run(w io.Writer) error {
	var b strings.Builder
	if err := writeArray(&b); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "wire=%q\n", b.String())
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
