package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"os"
)

// tag::classify[]
func classify(data []byte) string {
	_, err := jpeg.Decode(bytes.NewReader(data))
	if err == nil {
		return "complete image"
	}
	if _, ok := errors.AsType[jpeg.FormatError](err); ok {
		return "invalid"
	}
	if _, ok := errors.AsType[jpeg.UnsupportedError](err); ok {
		return "unsupported feature"
	}
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return "unexpected end"
	}
	return "other error"
}

// end::classify[]

func run(w io.Writer) error {
	var file bytes.Buffer
	m := image.NewGray(image.Rect(0, 0, 16, 16))
	if err := jpeg.Encode(&file, m, nil); err != nil {
		return err
	}
	data := file.Bytes()
	// The frame header follows the marker ff c0 and a length.
	i := bytes.Index(data, []byte{0xff, 0xc0})
	deep := bytes.Clone(data)
	deep[i+4] = 12 // bits per sample

	fmt.Fprintln(w, "whole file:", classify(data))
	fmt.Fprintln(w, "text:", classify([]byte("not a JPEG file")))
	fmt.Fprintln(w, "12-bit samples:", classify(deep))
	fmt.Fprintln(w, "cut in header:", classify(data[:i]))
	fmt.Fprintln(w, "cut in pixels:", classify(data[:len(data)-3]))
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
