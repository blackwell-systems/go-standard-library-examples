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
	var b bytes.Buffer
	if err := encodeChunks(&b, []byte{0}, []byte{0xAB, 0xFF}); err != nil {
		return err
	}
	text := b.String()
	got, err := io.ReadAll(hex.NewDecoder(strings.NewReader(text)))
	if err != nil {
		return err
	}
	var dump bytes.Buffer
	if err := dumpChunks(&dump, got[:1], got[1:]); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "hex=%s decoded=% x\ndump matches=%t\n",
		text, got, dump.String() == hex.Dump(got))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
