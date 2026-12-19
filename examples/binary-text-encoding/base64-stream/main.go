package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"os"
)

// tag::layered[]
func encodeChunks(w io.Writer, chunks ...string) error {
	buffer := bufio.NewWriter(w)
	enc := base64.NewEncoder(base64.StdEncoding, buffer)
	for _, chunk := range chunks {
		if _, err := io.WriteString(enc, chunk); err != nil {
			return err
		}
	}
	if err := enc.Close(); err != nil {
		return err
	}
	return buffer.Flush()
}

// end::layered[]

func run(w io.Writer) error {
	var b bytes.Buffer
	if err := encodeChunks(&b, "f", "oo", "b"); err != nil {
		return err
	}
	encoded := b.String()
	decoded, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, &b))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "encoded=%s decoded=%q\n",
		encoded, decoded)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
