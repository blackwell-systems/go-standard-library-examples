package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
)

func run(out io.Writer) error {
	// tag::chacha-partial-read[]
	seed := [32]byte{1}
	c := rand.NewChaCha8(seed)
	prefix := make([]byte, 3)
	c.Read(prefix)
	data, err := c.MarshalBinary()
	if err != nil {
		return err
	}
	// end::chacha-partial-read[]
	// tag::chacha-restore[]
	var restored rand.ChaCha8
	if err := restored.UnmarshalBinary(data); err != nil {
		return err
	}
	a, b := make([]byte, 5), make([]byte, 5)
	c.Read(a)
	restored.Read(b)
	if _, err := fmt.Fprintf(out, "%x + %x same=%t\n",
		prefix, a, bytes.Equal(a, b)); err != nil {
		return err
	}
	// end::chacha-restore[]
	// tag::chacha-append[]
	appended, err := restored.AppendBinary([]byte("state="))
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "prefix=%s then %d bytes\n",
		appended[:6], len(appended)-6); err != nil {
		return err
	}
	// end::chacha-append[]
	// tag::chacha-used[]
	source := rand.NewChaCha8([32]byte{2})
	snapshot, err := source.MarshalBinary()
	if err != nil {
		return err
	}
	used := rand.NewChaCha8([32]byte{1})
	used.Read(make([]byte, 3))
	var fresh rand.ChaCha8
	for _, c := range []*rand.ChaCha8{used, &fresh} {
		if err := c.UnmarshalBinary(snapshot); err != nil {
			return err
		}
	}
	next := make([]byte, 5)
	source.Read(next)
	fmt.Fprintf(out, "source %x\n", next)
	used.Read(next)
	fmt.Fprintf(out, "used   %x\n", next)
	fresh.Read(next)
	_, err = fmt.Fprintf(out, "fresh  %x\n", next)
	// end::chacha-used[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
