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
	if n, err := c.Read(prefix); err != nil || n != len(prefix) {
		return fmt.Errorf("short read: %d: %v", n, err)
	}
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
	if n, err := c.Read(a); err != nil || n != len(a) {
		return fmt.Errorf("short read: %d: %v", n, err)
	}
	if n, err := restored.Read(b); err != nil || n != len(b) {
		return fmt.Errorf("short read: %d: %v", n, err)
	}
	if _, err := fmt.Fprintf(out, "%x + %x replay=%t\n",
		prefix, a, bytes.Equal(a, b)); err != nil {
		return err
	}
	// end::chacha-restore[]
	// tag::chacha-append[]
	appended, err := restored.AppendBinary([]byte("state="))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "prefix=%s\n", appended[:6])
	// end::chacha-append[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
