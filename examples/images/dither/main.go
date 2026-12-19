package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::dither[]
	r := image.Rect(0, 0, 4, 2)
	src := image.NewUniform(color.Gray{Y: 100})
	p := color.Palette{color.Black, color.White}
	for _, d := range []struct {
		name string
		draw.Drawer
	}{
		{"Src", draw.Src},
		{"FloydSteinberg", draw.FloydSteinberg},
	} {
		dst := image.NewPaletted(r, p)
		d.Draw(dst, r, src, image.Point{})
		fmt.Fprintln(w, d.name)
		fmt.Fprintln(w, dst.Pix[:4])
		fmt.Fprintln(w, dst.Pix[4:])
	}
	// end::dither[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
