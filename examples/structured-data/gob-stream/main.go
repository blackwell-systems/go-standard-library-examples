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

func transfer(d *gob.Decoder, dst *received) error {
	return d.Decode(dst)
}

// end::evolution[]

func run(w io.Writer) error {
	var b bytes.Buffer
	e := gob.NewEncoder(&b)
	for _, v := range []sent{{ID: 7, Label: "north"}, {ID: 8}} {
		if err := e.Encode(v); err != nil {
			return err
		}
	}
	d := gob.NewDecoder(&b)
	dst := received{State: "local"}
	for range 2 {
		if err := transfer(d, &dst); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%d %q %q\n",
			dst.ID, dst.Label, dst.State); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
