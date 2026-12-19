package crop

import (
	"errors"
	"image"
	"image/color"
	"image/draw"
	"testing"
)

var errBounds = errors.New("crop outside source or budget")

// tag::crop-copy[]
func copyCrop(src image.Image, r image.Rectangle,
	maxPixels, maxBytes int) (*image.NRGBA, error) {
	if r.Empty() || !r.In(src.Bounds()) ||
		maxPixels <= 0 || maxBytes <= 0 {
		return nil, errBounds
	}
	w := uint(r.Max.X) - uint(r.Min.X)
	h := uint(r.Max.Y) - uint(r.Min.Y)
	if w > uint(maxPixels)/h || w > uint(maxBytes)/4/h {
		return nil, errBounds
	}
	dst := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
	for y := 0; y < int(h); y++ {
		for x := 0; x < int(w); x++ {
			dst.SetNRGBA(x, y, color.NRGBAModel.Convert(
				src.At(r.Min.X+x, r.Min.Y+y)).(color.NRGBA))
		}
	}
	return dst, nil
}

// end::crop-copy[]

func TestCropOwnership(t *testing.T) {
	src := image.NewNRGBA(image.Rect(-2, 3, 1, 5))
	hidden := color.NRGBA{R: 91, G: 17, A: 0}
	src.SetNRGBA(-1, 3, hidden)
	src.SetNRGBA(0, 4, color.NRGBA{R: 60, A: 128})
	dst, err := copyCrop(src, image.Rect(-1, 3, 1, 5), 4, 16)
	if err != nil {
		t.Fatal(err)
	}
	if dst.Bounds() != image.Rect(0, 0, 2, 2) || dst.Stride != 8 {
		t.Fatal(dst.Bounds(), dst.Stride)
	}
	if got := dst.NRGBAAt(0, 0); got != hidden {
		t.Fatal(got)
	}
	src.SetNRGBA(-1, 3, color.NRGBA{R: 255, A: 255})
	if got := dst.NRGBAAt(0, 0); got != hidden {
		t.Fatal(got)
	}
	if got := dst.NRGBAAt(1, 1); got != (color.NRGBA{R: 60, A: 128}) {
		t.Fatal(got)
	}
}

func TestCropAdmission(t *testing.T) {
	src := image.NewUniform(color.Black)
	max := int(^uint(0) >> 1)
	for _, r := range []image.Rectangle{
		image.Rect(0, 0, 0, 1), image.Rect(0, 0, 3, 2),
		image.Rect(-1<<30, 0, 1<<30, 1),
	} {
		if dst, err := copyCrop(src, r, 16, 16); dst != nil || !errors.Is(err, errBounds) {
			t.Fatal(r, dst, err)
		}
	}
	for _, budget := range [][2]int{{3, 16}, {4, 15}, {0, 16}, {4, 0}} {
		if dst, err := copyCrop(src, image.Rect(0, 0, 2, 2), budget[0], budget[1]); dst != nil || !errors.Is(err, errBounds) {
			t.Fatal(budget, dst, err)
		}
	}
	tiny := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	if dst, err := copyCrop(tiny, image.Rect(0, 0, 2, 1), max, max); dst != nil || !errors.Is(err, errBounds) {
		t.Fatal(dst, err)
	}
}

func TestExplicitMatte(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	src.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 128})
	dst := image.NewRGBA(src.Bounds())
	// tag::matte[]
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.Black),
		image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Over)
	// end::matte[]
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 128, A: 255}) {
		t.Fatal(got)
	}
}
