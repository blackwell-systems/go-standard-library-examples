package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::completion[]
	var b bytes.Buffer
	m := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	if err := png.Encode(&b, m); err != nil {
		return err
	}
	file := b.Bytes()
	cut := file[:len(file)-12] // the last chunk, IEND, is missing
	cfg, err := png.DecodeConfig(bytes.NewReader(cut))
	fmt.Fprintln(w, "configuration", cfg.Width, cfg.Height, err)
	_, err = png.Decode(bytes.NewReader(cut))
	fmt.Fprintln(w, "unexpected end:", errors.Is(err, io.ErrUnexpectedEOF))

	damaged := bytes.Clone(file)
	damaged[len(file)-13] ^= 1 // in the checksum of the pixel data
	_, err = png.Decode(bytes.NewReader(damaged))
	_, invalid := errors.AsType[png.FormatError](err)
	fmt.Fprintln(w, "invalid:", invalid)

	longer := append(bytes.Clone(file), "extra data"...)
	_, err = png.Decode(bytes.NewReader(longer))
	fmt.Fprintln(w, "extra data:", err)
	// end::completion[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
