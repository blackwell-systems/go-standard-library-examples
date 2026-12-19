package admission

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"io"
	"math"
	"testing"
)

var errAdmission = errors.New("image admission rejected")

// tag::image-budget[]
func admitDimensions(w, h, maxPixels int) bool {
	return w > 0 && h > 0 && maxPixels > 0 &&
		w <= maxPixels/h
}

// end::image-budget[]

func admit(r io.Reader, maxBytes int64, maxPixels int) (image.Image, error) {
	if maxBytes < 0 || maxBytes == math.MaxInt64 {
		return nil, errAdmission
	}
	wire, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(wire)) > maxBytes {
		return nil, errAdmission
	}
	// tag::image-config-check[]
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(wire))
	if err != nil {
		return nil, err
	}
	if !admitDimensions(cfg.Width, cfg.Height, maxPixels) {
		return nil, errAdmission
	}
	// end::image-config-check[]
	img, actual, err := image.Decode(bytes.NewReader(wire))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	if actual != kind || b.Empty() ||
		uint(b.Max.X)-uint(b.Min.X) != uint(cfg.Width) ||
		uint(b.Max.Y)-uint(b.Min.Y) != uint(cfg.Height) {
		return nil, errAdmission
	}
	return img, nil
}

// A deliberately synthetic format. Registration occurs once at package init,
// not per request. No standard codec behavior is inferred from this fixture.
func init() {
	image.RegisterFormat("gsl-image-fixture", "GSLI", decode, config)
}

func config(r io.Reader) (image.Config, error) {
	var header [6]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return image.Config{}, err
	}
	return image.Config{ColorModel: color.NRGBAModel,
		Width: int(header[4]), Height: int(header[5])}, nil
}

func decode(r io.Reader) (image.Image, error) {
	cfg, err := config(r)
	if err != nil {
		return nil, err
	}
	var tail [1]byte
	if _, err := io.ReadFull(r, tail[:]); err != nil {
		return nil, err
	}
	// M intentionally describes a mismatched result without huge allocation.
	if tail[0] == 'M' {
		cfg.Width++
	}
	return image.NewNRGBA(image.Rect(2, 3, 2+cfg.Width, 3+cfg.Height)), nil
}

func TestDimensions(t *testing.T) {
	for _, tc := range []struct {
		w, h, b int
		want    bool
	}{
		{3, 2, 6, true}, {3, 2, 5, false}, {0, 2, 6, false},
		{-1, 2, 6, false}, {1, 0, 6, false}, {1, 1, 0, false},
		{math.MaxInt, 2, math.MaxInt, false}, {math.MaxInt, 1, math.MaxInt, true},
	} {
		if got := admitDimensions(tc.w, tc.h, tc.b); got != tc.want {
			t.Fatal(tc, got)
		}
	}
}
func TestIndependentBudgets(t *testing.T) {
	wire := []byte{'G', 'S', 'L', 'I', 3, 2, 'V'}
	for _, tc := range []struct {
		bytes  int64
		pixels int
	}{{6, 6}, {7, 5}, {-1, 6}, {math.MaxInt64, 6}} {
		if img, err := admit(bytes.NewReader(wire), tc.bytes, tc.pixels); img != nil || !errors.Is(err, errAdmission) {
			t.Fatal(tc, img, err)
		}
	}
	img, err := admit(bytes.NewReader(wire), 7, 6)
	if err != nil || img.Bounds() != image.Rect(2, 3, 5, 5) {
		t.Fatal(img, err)
	}
}
func TestConfigIsNotCompletion(t *testing.T) {
	wire := []byte{'G', 'S', 'L', 'I', 3, 2}
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(wire))
	if err != nil || kind != "gsl-image-fixture" || cfg.Width != 3 {
		t.Fatal(cfg, kind, err)
	}
	if img, err := admit(bytes.NewReader(wire), 6, 6); img != nil || !errors.Is(err, io.EOF) {
		t.Fatal(img, err)
	}
}
func TestResultMismatch(t *testing.T) {
	wire := []byte{'G', 'S', 'L', 'I', 3, 2, 'M'}
	if img, err := admit(bytes.NewReader(wire), 7, 6); img != nil || !errors.Is(err, errAdmission) {
		t.Fatal(img, err)
	}
}
func TestUnknownFormat(t *testing.T) {
	if img, err := admit(bytes.NewReader([]byte("unknown")), 7, 6); img != nil || !errors.Is(err, image.ErrFormat) {
		t.Fatal(img, err)
	}
}
