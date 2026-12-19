package encode

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"testing"
)

// tag::temporary-pool[]
type pool struct {
	buffer     *png.EncoderBuffer
	gets, puts int
}

func (p *pool) Get() *png.EncoderBuffer {
	p.gets++
	b := p.buffer
	p.buffer = nil
	return b
}

func (p *pool) Put(b *png.EncoderBuffer) {
	p.puts++
	p.buffer = b
}

// end::temporary-pool[]

var errSink = errors.New("destination refused")

type prefixSink struct {
	data      []byte
	remaining int
}

func (w *prefixSink) Write(p []byte) (int, error) {
	n := min(w.remaining, len(p))
	w.data = append(w.data, p[:n]...)
	w.remaining -= n
	if n < len(p) {
		return n, errSink
	}
	return n, nil
}

func solid() *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	draw.Draw(m, m.Bounds(), image.NewUniform(color.NRGBA{R: 120, G: 120, B: 120, A: 128}), image.Point{}, draw.Src)
	return m
}

func TestPoolLifecycle(t *testing.T) {
	p := new(pool)
	enc := png.Encoder{BufferPool: p}
	m := solid()
	var first bytes.Buffer
	if err := enc.Encode(&first, m); err != nil {
		t.Fatal(err)
	}
	buf := p.buffer
	if buf == nil || p.gets != 1 || p.puts != 1 {
		t.Fatal("first temporary buffer was not returned")
	}
	sink := &prefixSink{remaining: 3}
	if err := enc.Encode(sink, m); !errors.Is(err, errSink) {
		t.Fatalf("error: %v", err)
	}
	if len(sink.data) != 3 || p.buffer != buf || p.gets != 2 || p.puts != 2 {
		t.Fatal("failure did not return buffer and preserve prefix")
	}
	var next bytes.Buffer
	if err := enc.Encode(&next, m); err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(&next)
	if err != nil {
		t.Fatal(err)
	}
	if p.buffer != buf || p.gets != 3 || p.puts != 3 || color.NRGBAModel.Convert(decoded.At(0, 0)) != m.NRGBAAt(0, 0) {
		t.Fatal("reused buffer or represented sample mismatch")
	}
}

// tag::explicit-matte[]
func flatten(src image.Image, matte color.Color) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0,
		src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(matte),
		image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min,
		draw.Over)
	return dst
}

// end::explicit-matte[]

func TestJPEGMatte(t *testing.T) {
	for _, tc := range []struct {
		name  string
		matte color.Color
	}{
		{"black", color.Black}, {"white", color.White},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := flatten(solid(), tc.matte)
			want := m.RGBAAt(8, 8)
			if want.A != 255 || (tc.name == "black" && want.R >= 100) || (tc.name == "white" && want.R <= 150) {
				t.Fatalf("matte sample %v", want)
			}
			var b bytes.Buffer
			if err := jpeg.Encode(&b, m, &jpeg.Options{Quality: 90}); err != nil {
				t.Fatal(err)
			}
			cfg, err := jpeg.DecodeConfig(bytes.NewReader(b.Bytes()))
			if err != nil || cfg.Width != 16 || cfg.Height != 16 {
				t.Fatalf("config %v %v", cfg, err)
			}
			decoded, err := jpeg.Decode(&b)
			if err != nil {
				t.Fatal(err)
			}
			got := color.NRGBAModel.Convert(decoded.At(8, 8)).(color.NRGBA)
			for _, d := range []int{int(got.R) - int(want.R), int(got.G) - int(want.G), int(got.B) - int(want.B)} {
				if d < -6 || d > 6 {
					t.Fatalf("sample %v, want near %v", got, want)
				}
			}
			if got.A != 255 {
				t.Fatal("decoded JPEG must be opaque in this fixture")
			}
		})
	}
}
