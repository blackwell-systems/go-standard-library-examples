package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strings"
)

// tag::level-roundtrip[]
func pack(input []byte, level int) ([]byte, error) {
	var encoded bytes.Buffer
	w, err := gzip.NewWriterLevel(&encoded, level)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(input); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return encoded.Bytes(), nil
}

// end::level-roundtrip[]

// tag::level-use[]
func run(out io.Writer) error {
	text := []byte(strings.Repeat("cedar,7\n", 128))
	random := make([]byte, len(text))
	rand.NewChaCha8([32]byte{}).Read(random)

	for _, level := range []int{0, 1, 9, -1, -2, 10} {
		packedText, err := pack(text, level)
		if err != nil {
			fmt.Fprintln(out, err)
			continue
		}
		packedRandom, err := pack(random, level)
		if err != nil {
			return err
		}
		fmt.Fprintf(out,
			"level %2d: text smaller=%t, random smaller=%t\n",
			level, len(packedText) < len(text),
			len(packedRandom) < len(random))
	}
	return nil
}

// end::level-use[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
