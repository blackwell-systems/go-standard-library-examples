package animation

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"testing"
)

// tag::animation-model[]
func animation() *gif.GIF {
	palette := color.Palette{color.Black, color.White}
	first := image.NewPaletted(image.Rect(0, 0, 4, 3), palette)
	next := image.NewPaletted(image.Rect(2, 1, 4, 3), palette)
	next.SetColorIndex(2, 1, 1)
	cfg := image.Config{ColorModel: palette, Width: 4, Height: 3}
	disposal := []byte{gif.DisposalNone, gif.DisposalBackground}
	return &gif.GIF{
		Image:           []*image.Paletted{first, next},
		Delay:           []int{3, 7},
		Disposal:        disposal,
		LoopCount:       2,
		Config:          cfg,
		BackgroundIndex: 0,
	}
}

// end::animation-model[]

// tag::animation-read[]
func TestFrameGeometry(t *testing.T) {
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, animation()); err != nil {
		t.Fatal(err)
	}
	data := b.Bytes()
	first, err := gif.Decode(bytes.NewReader(data))
	if err != nil || first.Bounds() != image.Rect(0, 0, 4, 3) {
		t.Fatalf("first frame: %v", err)
	}
	all, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil || len(all.Image) != 2 {
		t.Fatalf("sequence: %v", err)
	}
	if all.Image[1].Bounds() != image.Rect(2, 1, 4, 3) ||
		all.Image[1].ColorIndexAt(2, 1) != 1 ||
		all.Config.Width != 4 || all.Config.Height != 3 {
		t.Fatal("frame and screen geometry differ from policy")
	}
	if all.Delay[0] != 3 || all.Delay[1] != 7 ||
		all.LoopCount != 2 || all.BackgroundIndex != 0 ||
		all.Disposal[1] != gif.DisposalBackground {
		t.Fatal("animation metadata differs")
	}
}

// end::animation-read[]

func TestInvalidAnimation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*gif.GIF)
	}{
		{"delay count", func(g *gif.GIF) { g.Delay = g.Delay[:1] }},
		{"disposal count", func(g *gif.GIF) { g.Disposal = g.Disposal[:1] }},
		{"screen bounds", func(g *gif.GIF) { g.Config.Width = 3 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := animation()
			tc.change(g)
			if err := gif.EncodeAll(&bytes.Buffer{}, g); err == nil {
				t.Fatal("invalid sequence encoded successfully")
			}
		})
	}
}

// tag::frame-budget[]
func framesFit(g *gif.GIF, maxFrames, maxPixels int) bool {
	if maxFrames < 1 || maxPixels < 0 || len(g.Image) > maxFrames {
		return false
	}
	remaining := maxPixels
	for _, frame := range g.Image {
		if frame == nil {
			return false
		}
		size := frame.Bounds().Size()
		if size.X <= 0 || size.Y <= 0 || size.X > remaining/size.Y {
			return false
		}
		remaining -= size.X * size.Y
	}
	return true
}

// end::frame-budget[]

func TestPostDecodeBudget(t *testing.T) {
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, animation()); err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(&b)
	if err != nil {
		t.Fatal(err)
	}
	if !framesFit(g, 2, 16) || framesFit(g, 1, 16) || framesFit(g, 2, 15) {
		t.Fatal("frame budget mismatch")
	}
}
