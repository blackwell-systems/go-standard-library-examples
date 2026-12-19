package codecs

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"testing"
)

var errBudget = errors.New("image budget exceeded")

// tag::admit-config[]
func admit(data []byte, maxBytes, maxPixels int) (
	image.Image, string, error) {
	if len(data) > maxBytes || maxPixels < 1 {
		return nil, "", errBudget
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > maxPixels/cfg.Height {
		return nil, "", errBudget
	}
	im, actual, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	if actual != format ||
		im.Bounds().Size() != image.Pt(cfg.Width, cfg.Height) {
		return nil, "", errors.New("configuration mismatch")
	}
	return im, actual, nil
}

// end::admit-config[]

func sample() *image.NRGBA {
	im := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			im.SetNRGBA(x, y, color.NRGBA{R: 220, G: 40, B: 10, A: 255})
		}
	}
	return im
}

func TestDispatchAndBudgets(t *testing.T) {
	for _, tc := range []struct {
		name   string
		encode func(io.Writer, image.Image) error
	}{
		{"png", png.Encode},
		{"jpeg", func(w io.Writer, m image.Image) error { return jpeg.Encode(w, m, nil) }},
		{"gif", func(w io.Writer, m image.Image) error { return gif.Encode(w, m, nil) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b bytes.Buffer
			if err := tc.encode(&b, sample()); err != nil {
				t.Fatal(err)
			}
			data := b.Bytes()
			im, format, err := admit(data, len(data), 12)
			if err != nil || format != tc.name || im.Bounds().Size() != image.Pt(4, 3) {
				t.Fatalf("admit %s: %v", format, err)
			}
			for _, limits := range [][2]int{{len(data) - 1, 12}, {len(data), 11}} {
				im, _, err := admit(data, limits[0], limits[1])
				if im != nil || !errors.Is(err, errBudget) {
					t.Fatalf("budget: %v %v", im, err)
				}
			}
		})
	}
}

// tag::png-late-failure[]
func TestConfigIsNotCompletion(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, sample()); err != nil {
		t.Fatal(err)
	}
	data := b.Bytes()[:b.Len()-12] // remove IEND chunk
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != 4 || cfg.Height != 3 {
		t.Fatalf("config: %v %v", cfg, err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err == nil {
		t.Fatal("missing IEND accepted")
	}
	im, _, err := admit(data, len(data), 12)
	if im != nil || err == nil {
		t.Fatalf("admitted incomplete PNG: %v", err)
	}
}

// end::png-late-failure[]

// tag::png-pixel-roundtrip[]
func TestPNGRepresentation(t *testing.T) {
	im := image.NewNRGBA64(image.Rect(0, 0, 1, 1))
	want := color.NRGBA64{R: 0x1234, G: 0xabcd, B: 0x4567, A: 0x8000}
	im.SetNRGBA64(0, 0, want)
	levels := []png.CompressionLevel{
		png.DefaultCompression, png.NoCompression,
		png.BestSpeed, png.BestCompression,
	}
	for _, level := range levels {
		var b bytes.Buffer
		enc := png.Encoder{CompressionLevel: level}
		if err := enc.Encode(&b, im); err != nil {
			t.Fatal(err)
		}
		decoded, err := png.Decode(&b)
		if err != nil {
			t.Fatal(err)
		}
		got := color.NRGBA64Model.Convert(decoded.At(0, 0))
		if got != want {
			t.Fatalf("level %d: %v", level, got)
		}
	}
}

// end::png-pixel-roundtrip[]
