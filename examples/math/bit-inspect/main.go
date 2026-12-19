package main

import (
	"fmt"
	"io"
	"math/bits"
	"os"
)

// tag::first-set[]
func firstSet(x uint64) (int, bool) {
	if x == 0 {
		return 0, false
	}
	return bits.TrailingZeros64(x), true
}

// end::first-set[]

func run(out io.Writer) error {
	// tag::inspect-byte[]
	x := uint8(0b00101100)
	if _, err := fmt.Fprintf(out,
		"%08b: len=%d leading=%d trailing=%d ones=%d\n",
		x, bits.Len8(x), bits.LeadingZeros8(x),
		bits.TrailingZeros8(x), bits.OnesCount8(x)); err != nil {
		return err
	}
	// end::inspect-byte[]

	// tag::rotate-byte[]
	if _, err := fmt.Fprintf(out,
		"left=%08b right=%08b reverse=%08b\n",
		bits.RotateLeft8(x, 1), bits.RotateLeft8(x, -1),
		bits.Reverse8(x)); err != nil {
		return err
	}
	// end::rotate-byte[]

	// tag::reverse-word[]
	word := uint64(0x0123456789abcdef)
	if _, err := fmt.Fprintf(out, "byte reverse=%016x\n",
		bits.ReverseBytes64(word)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "bit reverse=%016x\n",
		bits.Reverse64(word)); err != nil {
		return err
	}
	// end::reverse-word[]
	i, ok := firstSet(uint64(x))
	if _, err := fmt.Fprintf(out, "first set: %d/%t\n", i, ok); err != nil {
		return err
	}
	i, ok = firstSet(0)
	_, err := fmt.Fprintf(out, "empty: %d/%t\n", i, ok)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
