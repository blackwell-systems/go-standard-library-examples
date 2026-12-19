package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
	"os"
)

// tag::explicit-matte[]
// flatten returns src over an opaque background. The result starts
// at (0, 0) and has its own pixels.
func flatten(src image.Image, matte color.Color) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(matte),
		image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Over)
	return dst
}

// end::explicit-matte[]

// near reports whether the middle pixel of m, after a JPEG round
// trip, is within 6 of a gray value in each component.
func near(m image.Image, gray int) (bool, error) {
	var file bytes.Buffer
	err := jpeg.Encode(&file, m, &jpeg.Options{Quality: 90})
	if err != nil {
		return false, err
	}
	decoded, err := jpeg.Decode(&file)
	if err != nil {
		return false, err
	}
	b := decoded.Bounds()
	c := color.RGBAModel.Convert(
		decoded.At(b.Dx()/2, b.Dy()/2)).(color.RGBA)
	for _, v := range []uint8{c.R, c.G, c.B} {
		if d := int(v) - gray; d < -6 || d > 6 {
			return false, nil
		}
	}
	return true, nil
}

func run(w io.Writer) error {
	// tag::matte-use[]
	src := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	gray := color.NRGBA{R: 120, G: 120, B: 120, A: 128}
	draw.Draw(src, src.Bounds(), image.NewUniform(gray),
		image.Point{}, draw.Src)

	black := flatten(src, color.Black)
	white := flatten(src, color.White)
	fmt.Fprintln(w, "composed", black.At(8, 8), white.At(8, 8))
	for _, c := range []struct {
		name string
		m    image.Image
		gray int
	}{
		{"black matte", black, 60},
		{"white matte", white, 187},
		{"no matte", src, 60},
	} {
		ok, err := near(c.m, c.gray)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, c.name, "near", c.gray, ok)
	}
	// end::matte-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
