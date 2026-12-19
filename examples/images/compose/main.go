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
	// tag::draw-clip[]
	src := image.NewRGBA(image.Rect(10, 0, 13, 1))
	for x := 10; x < 13; x++ {
		src.SetRGBA(x, 0, color.RGBA{R: uint8(x * 10), A: 255})
	}
	dst := image.NewRGBA(image.Rect(1, 0, 3, 1))
	draw.Draw(dst, image.Rect(0, 0, 3, 1), src,
		image.Pt(10, 0), draw.Src)
	fmt.Fprintln(w, "red", dst.RGBAAt(1, 0).R, dst.RGBAAt(2, 0).R)
	// end::draw-clip[]

	// tag::operators[]
	pixel := image.Rect(0, 0, 1, 1)
	red := image.NewUniform(color.NRGBA{R: 255, A: 128})
	for _, c := range []struct {
		name string
		mask image.Image
		op   draw.Op
	}{
		{"Src", nil, draw.Src},
		{"Over", nil, draw.Over},
		{"Src, zero mask", image.Transparent, draw.Src},
		{"Over, zero mask", image.Transparent, draw.Over},
	} {
		dst := image.NewRGBA(pixel)
		dst.SetRGBA(0, 0, color.RGBA{B: 255, A: 255})
		draw.DrawMask(dst, pixel, red, image.Point{},
			c.mask, image.Point{}, c.op)
		fmt.Fprintf(w, "%-15s %v\n", c.name, dst.RGBAAt(0, 0))
	}
	// end::operators[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
