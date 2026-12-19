package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
)

func run(out io.Writer) error {
	// tag::pcg-snapshot[]
	p := rand.NewPCG(7, 11)
	p.Uint64()
	data, err := p.MarshalBinary()
	if err != nil {
		return err
	}
	var restored rand.PCG
	if err := restored.UnmarshalBinary(data); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "original=%016x restored=%016x\n",
		p.Uint64(), restored.Uint64()); err != nil {
		return err
	}
	// end::pcg-snapshot[]
	// tag::pcg-append[]
	prefix := []byte("state=")
	appended, err := p.AppendBinary(prefix)
	if err != nil {
		return err
	}
	current, err := p.MarshalBinary()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "prefix=%s payload=%t\n",
		appended[:len(prefix)],
		bytes.Equal(appended[len(prefix):], current))
	// end::pcg-append[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
