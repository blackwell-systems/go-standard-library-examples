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
	// tag::alpha-representation[]
	straight := color.NRGBA{R: 255, A: 128}
	r, g, b, a := straight.RGBA()
	fmt.Fprintln(w, "RGBA method", r, g, b, a)
	fmt.Fprintln(w, "RGBAModel", color.RGBAModel.Convert(straight))

	hidden := color.NRGBA{R: 91, G: 17, A: 0}
	faint := color.NRGBA{R: 200, G: 100, B: 50, A: 3}
	for _, c := range []color.Color{hidden, faint} {
		stored := color.RGBAModel.Convert(c)
		fmt.Fprintln(w, c, "to", stored,
			"and back to", color.NRGBAModel.Convert(stored))
	}
	// end::alpha-representation[]

	// tag::invalid-color[]
	pixel := image.Rect(0, 0, 1, 1)
	for _, c := range []color.Color{
		color.NRGBA{R: 255, A: 128},
		color.RGBA{R: 255, A: 128}, // invalid: R exceeds A
	} {
		dst := image.NewRGBA(pixel)
		draw.Draw(dst, pixel, image.White, image.Point{}, draw.Src)
		draw.Draw(dst, pixel, image.NewUniform(c), image.Point{}, draw.Over)
		fmt.Fprintf(w, "%T over white %v\n", c, dst.RGBAAt(0, 0))
	}
	// end::invalid-color[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
