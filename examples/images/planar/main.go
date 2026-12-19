package main

import (
	"fmt"
	"image"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::chroma-offset[]
	m := image.NewYCbCr(image.Rect(-3, -3, 3, 3),
		image.YCbCrSubsampleRatio420)
	fmt.Fprintln(w, "YStride", m.YStride, "CStride", m.CStride)
	c := m.COffset(-1, -1)
	m.Cb[c], m.Cr[c] = 88, 142
	m.Y[m.YOffset(-1, -1)] = 31
	m.Y[m.YOffset(1, 1)] = 79
	for _, p := range []image.Point{{-1, -1}, {1, 1}} {
		fmt.Fprintln(w, p, "Y offset", m.YOffset(p.X, p.Y),
			"C offset", m.COffset(p.X, p.Y), m.YCbCrAt(p.X, p.Y))
	}
	// end::chroma-offset[]

	// tag::planar-alpha[]
	n := image.NewNYCbCrA(image.Rect(1, 1, 4, 4),
		image.YCbCrSubsampleRatio420)
	for i := range n.A {
		n.A[i] = 255
	}
	n.A[n.AOffset(2, 2)] = 0
	for _, p := range []image.Point{{2, 2}, {3, 3}} {
		fmt.Fprintln(w, p, "C offset", n.COffset(p.X, p.Y),
			"alpha", n.NYCbCrAAt(p.X, p.Y).A)
	}
	fmt.Fprintln(w, "opaque", n.Opaque())
	// end::planar-alpha[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
