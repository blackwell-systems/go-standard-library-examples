package main

import (
	"encoding/base32"
	"fmt"
	"io"
	"os"
)

// tag::base32-variants[]
func variants(src []byte) [3]string {
	return [3]string{
		base32.StdEncoding.EncodeToString(src),
		base32.HexEncoding.EncodeToString(src),
		base32.StdEncoding.WithPadding(base32.NoPadding).
			EncodeToString(src),
	}
}

// end::base32-variants[]

// tag::base32-stream[]
func encodeChunks(w io.Writer, chunks ...string) error {
	enc := base32.NewEncoder(base32.StdEncoding, w)
	for _, chunk := range chunks {
		if _, err := io.WriteString(enc, chunk); err != nil {
			return err
		}
	}
	return enc.Close()
}

// end::base32-stream[]

func run(w io.Writer) error {
	v := variants([]byte("foo"))
	_, err := fmt.Fprintf(w, "std=%s hex=%s raw=%s\n",
		v[0], v[1], v[2])
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
