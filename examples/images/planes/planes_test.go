package planes

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestPaletteStorage(t *testing.T) {
	// tag::palette-index[]
	p := color.Palette{color.Black, color.White, color.Transparent}
	im := image.NewPaletted(image.Rect(-2, 3, 1, 5), p)
	im.Set(-1, 3, color.Gray{Y: 200})
	im.SetColorIndex(0, 4, 2)
	index := im.ColorIndexAt(-1, 3)
	// end::palette-index[]
	if index != 1 || im.At(-1, 3) != color.White || im.Opaque() {
		t.Fatal(index, im.At(-1, 3), im.Opaque())
	}
	view := im.SubImage(image.Rect(-1, 3, 1, 5)).(*image.Paletted)
	view.SetColorIndex(0, 4, 0)
	if !im.Opaque() || view.Stride != 3 || im.ColorIndexAt(0, 4) != 0 {
		t.Fatal("view storage")
	}
	p[1] = color.RGBA{R: 255, A: 255}
	if im.At(-1, 3) != p[1] || view.At(-1, 3) != p[1] {
		t.Fatal("palette alias")
	}
}

func TestPaletteSelection(t *testing.T) {
	p := color.Palette{color.RGBA{A: 255}, color.RGBA{R: 2, A: 255}}
	if p.Index(color.RGBA{R: 1, A: 255}) != 0 {
		t.Fatal("tie")
	}
	if (color.Palette{}).Convert(color.White) != nil || (color.Palette{}).Index(color.White) != 0 {
		t.Fatal("empty")
	}
	a := color.Palette{color.Transparent, color.Black}
	if a.Index(color.Black) != 1 {
		t.Fatal("alpha")
	}
}

func TestChromaCoordinates(t *testing.T) {
	// tag::chroma-offset[]
	im := image.NewYCbCr(image.Rect(-3, -3, 3, 3),
		image.YCbCrSubsampleRatio420)
	a := im.COffset(-1, -1)
	b := im.COffset(1, 1)
	ya := im.YOffset(-1, -1)
	yb := im.YOffset(1, 1)
	// end::chroma-offset[]
	if a != 4 || b != 4 || ya != 14 || yb != 28 || im.CStride != 3 || im.YStride != 6 {
		t.Fatal(a, b, ya, yb, im.CStride, im.YStride)
	}
	im.Cb[a] = 88
	im.Cr[a] = 142
	im.Y[ya] = 31
	im.Y[yb] = 79
	if im.YCbCrAt(-1, -1) != (color.YCbCr{Y: 31, Cb: 88, Cr: 142}) || im.YCbCrAt(1, 1) != (color.YCbCr{Y: 79, Cb: 88, Cr: 142}) {
		t.Fatal("planes")
	}
	view := im.SubImage(image.Rect(-1, -1, 2, 2)).(*image.YCbCr)
	view.Cb[view.COffset(1, 1)] = 99
	if im.YCbCrAt(-1, -1).Cb != 99 || view.CStride != 3 {
		t.Fatal("shared chroma")
	}
}

func TestPlanarAlpha(t *testing.T) {
	// tag::planar-alpha[]
	im := image.NewNYCbCrA(image.Rect(1, 1, 4, 4),
		image.YCbCrSubsampleRatio420)
	for i := range im.A {
		im.A[i] = 255
	}
	im.A[im.AOffset(2, 2)] = 0
	view := im.SubImage(image.Rect(2, 2, 4, 4)).(*image.NYCbCrA)
	// end::planar-alpha[]
	if im.Opaque() || view.Opaque() || im.NYCbCrAAt(2, 2).A != 0 {
		t.Fatal("alpha")
	}
	if im.COffset(2, 2) != im.COffset(3, 3) || im.AOffset(2, 2) == im.AOffset(3, 3) || im.NYCbCrAAt(3, 3).A != 255 {
		t.Fatal("alpha shares chroma grouping")
	}
	view.A[view.AOffset(2, 2)] = 255
	if !im.Opaque() || !view.Opaque() {
		t.Fatal("shared alpha")
	}
}

func TestDither(t *testing.T) {
	// tag::dither[]
	r := image.Rect(0, 0, 4, 2)
	src := image.NewUniform(color.Gray{Y: 100})
	p := color.Palette{color.Black, color.White}
	plain := image.NewPaletted(r, p)
	dither := image.NewPaletted(r, p)
	draw.Src.Draw(plain, r, src, image.Point{})
	draw.FloydSteinberg.Draw(dither, r, src, image.Point{})
	// end::dither[]
	if !bytes.Equal(plain.Pix, make([]byte, 8)) {
		t.Fatal(plain.Pix)
	}
	if !bytes.Equal(dither.Pix, []byte{0, 1, 0, 0, 0, 1, 0, 1}) {
		t.Fatal(dither.Pix)
	}
}
