package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::hex-stream[]
func encodeChunks(w io.Writer, chunks ...[]byte) error {
	enc := hex.NewEncoder(w)
	for _, chunk := range chunks {
		if _, err := enc.Write(chunk); err != nil {
			return err
		}
	}
	return nil
}

// end::hex-stream[]

// tag::hex-dump[]
func dumpChunks(w io.Writer, chunks ...[]byte) error {
	dump := hex.Dumper(w)
	for _, chunk := range chunks {
		if _, err := dump.Write(chunk); err != nil {
			return err
		}
	}
	return dump.Close()
}

// end::hex-dump[]

func run(w io.Writer) error {
	// tag::hex-stream-use[]
	chunks := [][]byte{[]byte("go "), []byte("1.27\n")}
	var b bytes.Buffer
	if err := encodeChunks(&b, chunks...); err != nil {
		return err
	}
	text := b.String()
	fmt.Fprintln(w, text)

	for _, input := range []string{text, text[:5]} {
		r := hex.NewDecoder(strings.NewReader(input))
		raw, err := io.ReadAll(r)
		fmt.Fprintf(w, "%q %v\n", raw, err)
	}
	return dumpChunks(w, chunks...)
	// end::hex-stream-use[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
