package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"os"
)

// tag::append[]
type entry struct{ ID int }

func appendEntry(w io.Writer, v entry) error {
	return gob.NewEncoder(w).Encode(v)
}

// end::append[]

func run(w io.Writer) error {
	// tag::append-use[]
	var file bytes.Buffer
	for id := 1; id <= 2; id++ {
		if err := appendEntry(&file, entry{ID: id}); err != nil {
			return err
		}
	}
	one := gob.NewDecoder(bytes.NewReader(file.Bytes()))
	for range 2 {
		var v entry
		err := one.Decode(&v)
		fmt.Fprintf(w, "one decoder: %v %v\n", v, err)
	}
	src := bytes.NewReader(file.Bytes())
	for range 3 {
		var v entry
		err := gob.NewDecoder(src).Decode(&v)
		fmt.Fprintf(w, "new decoder: %v %v\n", v, err)
	}
	// end::append-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
