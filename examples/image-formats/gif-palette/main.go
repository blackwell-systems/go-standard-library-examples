package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"io"
	"os"
)

// tag::quantizer[]
// distinct selects the first different colors of an image.
type distinct struct{}

func (distinct) Quantize(
	p color.Palette, m image.Image,
) color.Palette {
	seen := make(map[color.Color]bool)
	b := m.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X && len(p) < cap(p); x++ {
			c := color.RGBAModel.Convert(m.At(x, y))
			if !seen[c] {
				seen[c] = true
				p = append(p, c)
			}
		}
	}
	return p
}

// end::quantizer[]

func run(w io.Writer) error {
	// tag::palette-options[]
	src := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	src.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	// The pixel at (1, 0) stays transparent.
	for _, o := range []*gif.Options{
		nil,
		{NumColors: 16},
		{NumColors: 16, Quantizer: distinct{}, Drawer: draw.Src},
	} {
		var file bytes.Buffer
		if err := gif.Encode(&file, src, o); err != nil {
			return err
		}
		m, err := gif.Decode(&file)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, m.At(0, 0), m.At(1, 0))
	}
	// end::palette-options[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
