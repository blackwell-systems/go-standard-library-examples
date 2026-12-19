package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
)

var errSpelling = errors.New("noncanonical base64 spelling")

// tag::canonical[]
func decodeCanonical(text string) ([]byte, error) {
	enc := base64.StdEncoding.Strict()
	raw, err := enc.DecodeString(text)
	if err != nil {
		return nil, err
	}
	if enc.EncodeToString(raw) != text {
		return nil, errSpelling
	}
	return raw, nil
}

// end::canonical[]

// tag::partial[]
func decodeInto(dst []byte, text string) ([]byte, error) {
	return base64.StdEncoding.AppendDecode(dst, []byte(text))
}

// end::partial[]

func run(w io.Writer) error {
	// tag::spellings[]
	std := base64.StdEncoding
	for _, text := range []string{"Zg==", "Zh==", "Zg==\r\n"} {
		raw, err := std.DecodeString(text)
		_, strictErr := std.Strict().DecodeString(text)
		_, exactErr := decodeCanonical(text)
		fmt.Fprintf(w, "%-12q %q %v strict=%t exact=%t\n",
			text, raw, err, strictErr == nil, exactErr == nil)
	}
	// end::spellings[]

	// tag::partial-use[]
	for _, text := range []string{"Zm9v$", "Zm9v\r\n$", "Zm9vZg"} {
		got, err := decodeInto([]byte{'!'}, text)
		var corrupt base64.CorruptInputError
		if errors.As(err, &corrupt) {
			fmt.Fprintf(w, "%-12q %q offset=%d\n",
				text, got, int64(corrupt))
		}
	}
	// end::partial-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
