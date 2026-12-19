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
	raw, err := base64.StdEncoding.DecodeString("Zh==")
	if err != nil {
		return err
	}
	_, strictErr := base64.StdEncoding.Strict().DecodeString("Zh==")
	_, spellingErr := decodeCanonical("Zg==\r\n")
	partial, err := decodeInto([]byte{'!'}, "Zm9v$")
	var corrupt base64.CorruptInputError
	if !errors.As(err, &corrupt) {
		return fmt.Errorf("expected corrupt input, got %v", err)
	}
	_, err = fmt.Fprintf(w,
		"ordinary=%q strict rejects=%t\ncanonical rejects CRLF=%t\npartial=%q offset=%d\n",
		raw, strictErr != nil, errors.Is(spellingErr, errSpelling),
		partial, corrupt)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
