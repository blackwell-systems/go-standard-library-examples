package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/quotedprintable"
	"os"
	"strings"
)

// tag::encode[]
func encode(dst io.Writer, text string, binary bool) error {
	q := quotedprintable.NewWriter(dst)
	q.Binary = binary
	n, err := io.WriteString(q, text)
	if err != nil {
		return fmt.Errorf("write after %d bytes: %w", n, err)
	}
	if err := q.Close(); err != nil {
		return fmt.Errorf("close: %w", err)
	}
	return nil
}

// end::encode[]

// tag::full[]
type full struct{}

func (full) Write([]byte) (int, error) {
	return 0, errors.New("destination full")
}

// end::full[]

func run(w io.Writer) error {
	// tag::encode-use[]
	for _, binary := range []bool{false, true} {
		var b bytes.Buffer
		if err := encode(&b, "a=b \nend", binary); err != nil {
			return err
		}
		fmt.Fprintf(w, "binary=%t %q\n", binary, b.String())
	}
	fmt.Fprintln(w, encode(full{}, "oak", false))
	// end::encode-use[]

	// tag::decode[]
	for _, s := range []string{
		"oak=\r\nleaf", "oak=\nleaf", "oak=XX", "oak=", "oak\x00leaf",
	} {
		b, err := io.ReadAll(
			quotedprintable.NewReader(strings.NewReader(s)))
		fmt.Fprintf(w, "%-14q %-9q failed=%t\n", s, b, err != nil)
	}
	// end::decode[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
