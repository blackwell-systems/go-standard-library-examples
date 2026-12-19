package main

import (
	"encoding/base32"
	"fmt"
	"io"
	"os"
	"strings"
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
	fmt.Fprintf(w, "std=%s hex=%s raw=%s\n", v[0], v[1], v[2])
	if err := encodeChunks(w, "f", "oo", "bar"); err != nil {
		return err
	}
	fmt.Fprintln(w)

	// tag::base32-raw[]
	raw := base32.StdEncoding.WithPadding(base32.NoPadding)
	for _, text := range []string{"MZXW6", "MZXW6Y", "mzxw6"} {
		got, err := raw.DecodeString(text)
		fmt.Fprintf(w, "%s: %q %v\n", text, got, err)
	}
	pieces := io.MultiReader(strings.NewReader("MZXW6"),
		strings.NewReader("YTB"))
	got, err := io.ReadAll(base32.NewDecoder(raw, pieces))
	fmt.Fprintf(w, "MZXW6 then YTB: %q %v\n", got, err)
	// end::base32-raw[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
