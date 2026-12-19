package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"strings"
)

var errTooLarge = errors.New("image too large")

// tag::image-budget[]
// admit decodes an image of at most maxBytes encoded bytes and
// maxPixels pixels. The caller owns the result.
func admit(r io.Reader, maxBytes int64, maxPixels int) (
	image.Image, error,
) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, errTooLarge
	}
	if err := checkHeader(data, maxPixels); err != nil {
		return nil, err
	}
	m, _, err := image.Decode(bytes.NewReader(data))
	return m, err
}

// end::image-budget[]

// tag::image-config-check[]
func checkHeader(data []byte, maxPixels int) error {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return err
	}
	if format != "jpeg" && format != "png" {
		return fmt.Errorf("format %s is not accepted", format)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > maxPixels/cfg.Height {
		return errTooLarge
	}
	return nil
}

// end::image-config-check[]

// claimSize returns a copy of a PNG file whose header declares
// another width and height, with a matching checksum.
func claimSize(file []byte, width, height uint32) []byte {
	out := bytes.Clone(file)
	binary.BigEndian.PutUint32(out[16:], width)
	binary.BigEndian.PutUint32(out[20:], height)
	binary.BigEndian.PutUint32(out[29:], crc32.ChecksumIEEE(out[12:29]))
	return out
}

func describe(m image.Image, err error) string {
	switch {
	case err == nil:
		return "accepted " + m.Bounds().String()
	case errors.Is(err, image.ErrFormat):
		return "unknown format"
	case errors.Is(err, io.ErrUnexpectedEOF):
		return "incomplete file"
	}
	return err.Error()
}

func run(w io.Writer) error {
	small := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	var p, g bytes.Buffer
	if err := png.Encode(&p, small); err != nil {
		return err
	}
	if err := gif.Encode(&g, small, nil); err != nil {
		return err
	}
	// tag::upload-use[]
	file := p.String() // a PNG of 3 by 2 pixels
	size := int64(len(file))
	huge := string(claimSize(p.Bytes(), 50_000, 50_000))
	for _, c := range []struct {
		name, data string
		maxBytes   int64
		maxPixels  int
	}{
		{"exact limits", file, size, 6},
		{"one byte over", file, size - 1, 6},
		{"one pixel over", file, size, 5},
		{"huge claim", huge, size, 1_000_000},
		{"end missing", file[:size-12], size, 6},
		{"GIF", g.String(), 1 << 20, 6},
		{"text", "not an image", size, 6},
	} {
		m, err := admit(strings.NewReader(c.data),
			c.maxBytes, c.maxPixels)
		fmt.Fprintf(w, "%-15s %s\n", c.name, describe(m, err))
	}
	// end::upload-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
