package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"os"
)

// tag::evolution[]
type sent struct {
	ID    int64
	Label string
}

type received struct {
	Label string
	ID    int16
	State string
}

// end::evolution[]

func run(w io.Writer) error {
	// tag::evolution-use[]
	var b bytes.Buffer
	e := gob.NewEncoder(&b)
	for _, v := range []sent{{ID: 7, Label: "north"}, {ID: 8}} {
		if err := e.Encode(v); err != nil {
			return err
		}
	}
	for _, reuse := range []bool{false, true} {
		d := gob.NewDecoder(bytes.NewReader(b.Bytes()))
		dst := received{State: "local"}
		for range 2 {
			if !reuse {
				dst = received{}
			}
			if err := d.Decode(&dst); err != nil {
				return err
			}
			fmt.Fprintf(w, "reuse=%t %+v\n", reuse, dst)
		}
	}
	// end::evolution-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
