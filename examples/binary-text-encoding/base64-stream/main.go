package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"strings"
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
	std := base64.StdEncoding
	if err := encodeChunks(w, "f", "oo", "b"); err != nil {
		return err
	}
	fmt.Fprintln(w, "  one stream")
	for _, chunk := range []string{"f", "oo", "b"} {
		io.WriteString(w, std.EncodeToString([]byte(chunk)))
	}
	fmt.Fprintln(w, "  separate encodings")

	// tag::stream-join[]
	whole := strings.NewReader("Zg==b28=")
	raw, err := io.ReadAll(base64.NewDecoder(std, whole))
	fmt.Fprintf(w, "in one piece:  %q %v\n", raw, err)

	pieces := io.MultiReader(strings.NewReader("Zg=="),
		strings.NewReader("b28="))
	raw, err = io.ReadAll(base64.NewDecoder(std, pieces))
	fmt.Fprintf(w, "in two pieces: %q %v\n", raw, err)
	// end::stream-join[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
