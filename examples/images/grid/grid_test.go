package grid

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestGeometry(t *testing.T) {
	// tag::half-open[]
	r := image.Rect(-2, 3, 2, 5)
	if r.Size() != image.Pt(4, 2) {
		t.Fatal(r.Size())
	}
	if !r.Min.In(r) || r.Max.In(r) || !image.Pt(1, 4).In(r) {
		t.Fatal("half-open domain")
	}
	// end::half-open[]
	if got := r.Intersect(image.Rect(0, 2, 5, 4)); got != image.Rect(0, 3, 2, 4) {
		t.Fatal(got)
	}
	if got := r.Union(image.Rect(0, 2, 5, 4)); got != image.Rect(-2, 2, 5, 5) {
		t.Fatal(got)
	}
	if r.Overlaps(image.Rect(2, 3, 4, 5)) || !r.Intersect(image.Rect(2, 3, 4, 5)).Empty() {
		t.Fatal("touching rectangles")
	}
	if got := image.Pt(-3, 2).Mod(r); got != image.Pt(1, 4) {
		t.Fatal(got)
	}
	if got := (image.Rectangle{Min: r.Max, Max: r.Min}).Canon(); got != r {
		t.Fatal(got)
	}
}

func TestSubimageOwnership(t *testing.T) {
	r := image.Rect(-2, 3, 1, 5)
	parent := image.NewRGBA(r)
	if parent.Stride != 12 || len(parent.Pix) != 24 || parent.PixOffset(0, 4) != 20 {
		t.Fatal("packed layout")
	}
	// tag::subimage-copy[]
	sub := parent.SubImage(image.Rect(-1, 3, 3, 5)).(*image.RGBA)
	sub.SetRGBA(0, 4, color.RGBA{R: 70, A: 255})
	dst := image.NewRGBA(sub.Bounds())
	draw.Draw(dst, dst.Bounds(), sub, sub.Bounds().Min, draw.Src)
	sub.SetRGBA(0, 4, color.RGBA{R: 90, A: 255})
	// end::subimage-copy[]
	if sub.Bounds() != image.Rect(-1, 3, 1, 5) || sub.Stride != parent.Stride || sub.PixOffset(0, 4) != 16 {
		t.Fatal("subimage descriptor")
	}
	if parent.RGBAAt(0, 4).R != 90 || dst.RGBAAt(0, 4).R != 70 || dst.Stride != 8 {
		t.Fatal("shared vs owned pixels")
	}
	if got := parent.RGBAAt(r.Max.X, r.Min.Y); got != (color.RGBA{}) {
		t.Fatal(got)
	}
	parent.SetRGBA(r.Max.X, r.Min.Y, color.RGBA{G: 255, A: 255})
	if got := parent.RGBAAt(0, 4); got.R != 90 {
		t.Fatal(got)
	}
}

func TestAssociatedAlpha(t *testing.T) {
	// tag::alpha-representation[]
	straight := color.NRGBA{R: 255, A: 128}
	r, g, b, a := straight.RGBA()
	associated := color.RGBAModel.Convert(straight).(color.RGBA)
	if r != 32896 || g != 0 || b != 0 || a != 32896 {
		t.Fatalf("associated=(%d,%d,%d,%d)", r, g, b, a)
	}
	if associated != (color.RGBA{R: 128, A: 128}) {
		t.Fatal(associated)
	}
	// end::alpha-representation[]
	hidden := color.NRGBA{R: 255, G: 90, A: 0}
	if got := color.RGBAModel.Convert(hidden).(color.RGBA); got != (color.RGBA{}) {
		t.Fatal(got)
	}
	if got := color.NRGBAModel.Convert(color.RGBAModel.Convert(hidden)).(color.NRGBA); got != (color.NRGBA{}) {
		t.Fatal(got)
	}
	img := image.NewNRGBA(image.Rect(2, -1, 3, 0))
	img.SetNRGBA(2, -1, hidden)
	if got := img.NRGBAAt(2, -1); got != hidden {
		t.Fatal(got)
	}
	// A zero associated color cannot preserve a hidden straight color.
	if got := img.RGBA64At(2, -1); got != (color.RGBA64{}) {
		t.Fatal(got)
	}
}

func TestDrawClippingAndOperators(t *testing.T) {
	src := image.NewRGBA(image.Rect(10, 0, 13, 1))
	for x := 10; x < 13; x++ {
		src.SetRGBA(x, 0, color.RGBA{R: uint8(x * 10), A: 255})
	}
	dst := image.NewRGBA(image.Rect(1, 0, 3, 1))
	// tag::draw-clip[]
	draw.Draw(dst, image.Rect(0, 0, 3, 1), src,
		image.Pt(10, 0), draw.Src)
	if dst.RGBAAt(1, 0).R != 110 || dst.RGBAAt(2, 0).R != 120 {
		t.Fatal("source alignment changed after clipping")
	}
	// end::draw-clip[]
	bounds := image.Rect(0, 0, 1, 1)
	dst = image.NewRGBA(bounds)
	blue := color.RGBA{B: 255, A: 255}
	red := image.NewUniform(color.RGBA{R: 128, A: 128})
	dst.SetRGBA(0, 0, blue)
	draw.Draw(dst, bounds, red, image.Point{}, draw.Src)
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 128, A: 128}) {
		t.Fatal(got)
	}
	dst.SetRGBA(0, 0, blue)
	draw.Draw(dst, bounds, red, image.Point{}, draw.Over)
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 128, B: 127, A: 255}) {
		t.Fatal(got)
	}
	dst.SetRGBA(0, 0, blue)
	mask := image.NewUniform(color.Alpha{A: 0})
	draw.DrawMask(dst, bounds, red, image.Point{}, mask, image.Point{}, draw.Over)
	if got := dst.RGBAAt(0, 0); got != blue {
		t.Fatal(got)
	}
	draw.DrawMask(dst, bounds, red, image.Point{}, mask, image.Point{}, draw.Src)
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatal(got)
	}
}
