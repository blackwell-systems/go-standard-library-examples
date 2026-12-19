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
	raw := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	text := spell(raw)
	if _, err := fmt.Fprintf(w, "raw=% x (%d bytes)\n",
		raw, len(raw)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "hex=%s (%d bytes)\n",
		text, len(text)); err != nil {
		return err
	}
	got, err := decodeField([]byte{0xA5}, "12xz")
	var invalid hex.InvalidByteError
	if !errors.As(err, &invalid) {
		return fmt.Errorf("expected invalid hex byte, got %v", err)
	}
	_, err = fmt.Fprintf(w, "partial=% x invalid=%c\n", got, invalid)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
