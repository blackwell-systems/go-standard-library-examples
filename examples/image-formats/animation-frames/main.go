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

// tag::animation-model[]
func animation() *gif.GIF {
	p := color.Palette{color.Black, color.White}
	first := image.NewPaletted(image.Rect(0, 0, 4, 3), p)
	next := image.NewPaletted(image.Rect(2, 1, 4, 3), p)
	next.SetColorIndex(2, 1, 1)
	return &gif.GIF{
		Image:     []*image.Paletted{first, next},
		Delay:     []int{3, 7},
		Disposal:  []byte{gif.DisposalNone, gif.DisposalBackground},
		LoopCount: 2,
		Config:    image.Config{ColorModel: p, Width: 4, Height: 3},
	}
}

// end::animation-model[]

func run(w io.Writer) error {
	// tag::animation-read[]
	var file bytes.Buffer
	if err := gif.EncodeAll(&file, animation()); err != nil {
		return err
	}
	still, err := gif.Decode(bytes.NewReader(file.Bytes()))
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "Decode", still.Bounds())

	all, err := gif.DecodeAll(bytes.NewReader(file.Bytes()))
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "DecodeAll", all.Config.Width, all.Config.Height,
		"loop count", all.LoopCount)
	for i, frame := range all.Image {
		fmt.Fprintln(w, "  frame", i, frame.Bounds(),
			"delay", all.Delay[i], "disposal", all.Disposal[i])
	}
	// end::animation-read[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
