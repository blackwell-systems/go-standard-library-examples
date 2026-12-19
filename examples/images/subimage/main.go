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
	// tag::subimage-copy[]
	parent := image.NewRGBA(image.Rect(-2, 3, 1, 5))
	view := parent.SubImage(image.Rect(-1, 3, 3, 5)).(*image.RGBA)
	dst := image.NewRGBA(view.Bounds())
	for _, m := range []*image.RGBA{parent, view, dst} {
		fmt.Fprintln(w, m.Bounds(), "stride", m.Stride,
			"offset", m.PixOffset(0, 4), "bytes", len(m.Pix))
	}

	view.SetRGBA(0, 4, color.RGBA{R: 70, A: 255})
	draw.Draw(dst, dst.Bounds(), view, view.Bounds().Min, draw.Src)
	view.SetRGBA(0, 4, color.RGBA{R: 90, A: 255})
	fmt.Fprintln(w, "parent", parent.RGBAAt(0, 4).R)
	fmt.Fprintln(w, "copy", dst.RGBAAt(0, 4).R)

	outside := parent.SubImage(image.Rect(5, 5, 9, 9))
	fmt.Fprintln(w, "outside", outside.Bounds())
	// end::subimage-copy[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
