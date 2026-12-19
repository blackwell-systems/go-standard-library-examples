package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::borrow[]
func borrow() error {
	r := bufio.NewReaderSize(strings.NewReader("abc:def"), 16)
	view, err := r.Peek(3)
	if err != nil {
		return err
	}
	saved := bytes.Clone(view)
	if _, err := r.Discard(4); err != nil {
		return err
	}
	rest, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	fmt.Printf("saved: %q rest: %q\n", saved, rest)
	return nil
}

// end::borrow[]

// tag::runes[]
func runes() error {
	r := bufio.NewReader(strings.NewReader("é\xff"))
	first, width, err := r.ReadRune()
	if err != nil {
		return err
	}
	fmt.Printf("first: %U %d\n", first, width)
	if err := r.UnreadRune(); err != nil {
		return err
	}
	again, width, err := r.ReadRune()
	if err != nil {
		return err
	}
	fmt.Printf("again: %U %d\n", again, width)
	bad, width, err := r.ReadRune()
	if err != nil {
		return err
	}
	fmt.Printf("invalid: %U %d\n", bad, width)
	return nil
}

// end::runes[]

func main() {
	for _, demo := range []func() error{borrow, runes} {
		if err := demo(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
