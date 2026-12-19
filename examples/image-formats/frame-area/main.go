package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"io"
	"os"
)

func run(w io.Writer) error {
	p := color.Palette{color.Black, color.White}
	frame := image.NewPaletted(image.Rect(0, 0, 200, 200), p)
	var g gif.GIF
	for range 50 {
		g.Image = append(g.Image, frame)
		g.Delay = append(g.Delay, 10)
	}
	var file bytes.Buffer
	if err := gif.EncodeAll(&file, &g); err != nil {
		return err
	}

	// tag::frame-area[]
	size := file.Len()
	cfg, err := gif.DecodeConfig(bytes.NewReader(file.Bytes()))
	if err != nil {
		return err
	}
	all, err := gif.DecodeAll(&file)
	if err != nil {
		return err
	}
	area := 0
	for _, m := range all.Image {
		area += m.Bounds().Dx() * m.Bounds().Dy()
	}
	fmt.Fprintln(w, "configuration", cfg.Width*cfg.Height, "pixels")
	fmt.Fprintln(w, "all frames", area, "pixels")
	fmt.Fprintln(w, "over 50 pixels per byte:", area > 50*size)
	// end::frame-area[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
