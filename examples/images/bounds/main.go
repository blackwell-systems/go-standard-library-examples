package main

import (
	"fmt"
	"image"
	"io"
	"os"
)

// tag::count[]
func countOpaque(m image.Image) int {
	b := m.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := m.At(x, y).RGBA(); a == 0xffff {
				n++
			}
		}
	}
	return n
}

// end::count[]

func run(w io.Writer) error {
	// tag::half-open[]
	r := image.Rect(-2, 3, 2, 5)
	fmt.Fprintln(w, "r", r, "size", r.Size())
	fmt.Fprintln(w, "Min in r:", r.Min.In(r), "Max in r:", r.Max.In(r))

	s := image.Rect(0, 2, 5, 4)
	fmt.Fprintln(w, "s", s)
	fmt.Fprintln(w, "intersection", r.Intersect(s))
	fmt.Fprintln(w, "union", r.Union(s))

	next := image.Rect(2, 3, 5, 5)
	fmt.Fprintln(w, "adjacent overlaps:", r.Overlaps(next))

	none := image.Rect(7, 7, 7, 9)
	fmt.Fprintln(w, "empty in r:", none.In(r))
	fmt.Fprintln(w, "union with empty", r.Union(none))
	fmt.Fprintln(w, "wrapped", image.Pt(-3, 2).Mod(r))
	// end::half-open[]
	fmt.Fprintln(w, "opaque pixels", countOpaque(r))
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
