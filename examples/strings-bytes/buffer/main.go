package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::peek[]
func peek(b *bytes.Buffer) (string, int, error) {
	p, err := b.Peek(5)
	if len(p) > 0 {
		p[0] = 'X'
	}
	return string(p), b.Len(), err
}

// end::peek[]

// tag::commit[]
func commit(b *bytes.Buffer, n int64) (int, error) {
	b.Grow(24)
	p := b.AvailableBuffer()
	p = strconv.AppendInt(p, n, 10)
	p = append(p, '\n')
	return b.Write(p)
}

// end::commit[]

func run(w io.Writer) error {
	b := bytes.NewBufferString("abc")
	p, n, err := peek(b)
	if err != io.EOF {
		return fmt.Errorf("expected short Peek, got %v", err)
	}
	if _, err := fmt.Fprintf(w, "peek: %q len=%d eof=%t\n",
		p, n, err == io.EOF); err != nil {
		return err
	}
	c := b.Next(1)
	if _, err := fmt.Fprintf(w, "next: %q rest: %q\n",
		c, b.String()); err != nil {
		return err
	}
	if _, err := commit(b, 42); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "committed: %q\n", b.String())
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
