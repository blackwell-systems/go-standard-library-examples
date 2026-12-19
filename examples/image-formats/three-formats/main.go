package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::encode[]
	want := color.NRGBA{R: 220, G: 40, B: 10, A: 128}
	src := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	draw.Draw(src, src.Bounds(), image.NewUniform(want),
		image.Point{}, draw.Src)

	var g, j, p bytes.Buffer
	if err := gif.Encode(&g, src, nil); err != nil {
		return err
	}
	if err := jpeg.Encode(&j, src, nil); err != nil {
		return err
	}
	if err := png.Encode(&p, src); err != nil {
		return err
	}
	for _, file := range []*bytes.Buffer{&g, &j, &p} {
		m, format, err := image.Decode(file)
		if err != nil {
			return err
		}
		got := color.NRGBAModel.Convert(m.At(0, 0))
		fmt.Fprintf(w, "%-4s %-15T unchanged %v\n",
			format, m, got == want)
	}
	// end::encode[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
