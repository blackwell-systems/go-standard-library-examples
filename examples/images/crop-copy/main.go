package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io"
	"os"
)

var (
	errOutside  = errors.New("crop is empty or outside the image")
	errTooLarge = errors.New("crop has too many pixels")
)

// tag::crop-copy[]
// cropCopy returns the pixels of src inside r as a new image that
// starts at (0, 0). The result shares no storage with src.
func cropCopy(src image.Image, r image.Rectangle, maxPixels int) (
	*image.NRGBA, error,
) {
	if r.Empty() || !r.In(src.Bounds()) {
		return nil, errOutside
	}
	w, h := r.Dx(), r.Dy()
	if w <= 0 || h <= 0 || w > maxPixels/h {
		return nil, errTooLarge
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), src, r.Min, draw.Src)
	return dst, nil
}

// end::crop-copy[]

func run(w io.Writer) error {
	// tag::crop-use[]
	src := image.NewNRGBA(image.Rect(-2, 3, 1, 5))
	src.SetNRGBA(-1, 3, color.NRGBA{R: 91, G: 17, A: 0})
	src.SetNRGBA(0, 4, color.NRGBA{R: 60, A: 128})

	dst, err := cropCopy(src, image.Rect(-1, 3, 1, 5), 4)
	if err != nil {
		return err
	}
	src.SetNRGBA(-1, 3, color.NRGBA{B: 255, A: 255})
	fmt.Fprintln(w, dst.Bounds(), "stride", dst.Stride)
	fmt.Fprintln(w, dst.NRGBAAt(0, 0), dst.NRGBAAt(1, 1))

	_, err = cropCopy(src, image.Rect(-1, 3, 1, 5), 3)
	fmt.Fprintln(w, err)
	_, err = cropCopy(src, image.Rect(-1, 3, 2, 5), 100)
	fmt.Fprintln(w, err)
	// end::crop-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
