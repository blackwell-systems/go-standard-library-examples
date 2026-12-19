package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::samples[]
	want := color.NRGBA64{R: 0x1234, G: 0xabcd, B: 0x4567, A: 0x8000}
	m := image.NewNRGBA64(image.Rect(0, 0, 1, 1))
	m.SetNRGBA64(0, 0, want)
	for _, level := range []png.CompressionLevel{
		png.DefaultCompression, png.NoCompression,
		png.BestSpeed, png.BestCompression,
	} {
		var file bytes.Buffer
		enc := png.Encoder{CompressionLevel: level}
		if err := enc.Encode(&file, m); err != nil {
			return err
		}
		decoded, err := png.Decode(&file)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "level %2d %T unchanged %v\n",
			level, decoded, decoded.At(0, 0) == want)
	}
	// end::samples[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
