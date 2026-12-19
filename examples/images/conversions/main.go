package main

import (
	"fmt"
	"image/color"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::conversions[]
	y, cb, cr := color.RGBToYCbCr(255, 0, 0)
	r, g, b := color.YCbCrToRGB(y, cb, cr)
	fmt.Fprintln(w, "red as YCbCr", y, cb, cr, "and back", r, g, b)

	half := color.NRGBA{R: 255, G: 255, B: 255, A: 128}
	for _, m := range []color.Model{
		color.GrayModel, color.YCbCrModel,
		color.CMYKModel, color.NYCbCrAModel,
	} {
		c := m.Convert(half)
		fmt.Fprintf(w, "%T %v\n", c, c)
	}
	// end::conversions[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
