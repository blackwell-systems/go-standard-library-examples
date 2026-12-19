package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::hex-representation[]
func spell(raw []byte) string {
	return hex.EncodeToString(raw)
}

// end::hex-representation[]

// tag::hex-prefix[]
func decodeField(dst []byte, text string) ([]byte, error) {
	return hex.AppendDecode(dst, []byte(text))
}

// end::hex-prefix[]

func run(w io.Writer) error {
	// tag::hex-use[]
	raw := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	text := spell(raw)
	fmt.Fprintf(w, "%d bytes become %s, %d characters\n",
		len(raw), text, len(text))

	for _, text := range []string{"12AB", "12f", "12xz"} {
		got, err := decodeField([]byte{0xA5}, text)
		var invalid hex.InvalidByteError
		switch {
		case errors.Is(err, hex.ErrLength):
			fmt.Fprintf(w, "%s: % x, odd length\n", text, got)
		case errors.As(err, &invalid):
			fmt.Fprintf(w, "%s: % x, invalid byte %q\n",
				text, got, byte(invalid))
		default:
			fmt.Fprintf(w, "%s: % x, %v\n", text, got, err)
		}
	}
	// end::hex-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
