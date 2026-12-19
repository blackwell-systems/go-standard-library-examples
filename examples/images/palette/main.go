package main

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::palette-index[]
	p := color.Palette{color.Black, color.White, color.Transparent}
	m := image.NewPaletted(image.Rect(-2, 3, 1, 5), p)
	m.Set(-1, 3, color.Gray{Y: 200})
	m.SetColorIndex(0, 4, 2)
	fmt.Fprintln(w, "indices", m.ColorIndexAt(-1, 3),
		m.ColorIndexAt(0, 4), "opaque", m.Opaque())

	view := m.SubImage(image.Rect(-1, 3, 1, 5)).(*image.Paletted)
	view.SetColorIndex(0, 4, 0)
	fmt.Fprintln(w, "after write through view",
		m.ColorIndexAt(0, 4), "opaque", m.Opaque())

	p[1] = color.RGBA{R: 255, A: 255}
	fmt.Fprintln(w, "after palette change",
		m.ColorIndexAt(-1, 3), m.At(-1, 3), view.At(-1, 3))
	// end::palette-index[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
