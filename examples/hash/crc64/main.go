package main

import (
	"fmt"
	"hash/crc64"
	"io"
	"math/bits"
	"os"
)

// tag::ecma182[]
const conventional = 0x42f0e1eba9ea3693

func ecma182(p []byte) uint64 {
	var crc uint64
	for _, b := range p {
		crc ^= uint64(b) << 56
		for range 8 {
			high := crc >> 63
			crc <<= 1
			if high == 1 {
				crc ^= conventional
			}
		}
	}
	return crc
}

// end::ecma182[]

func run(w io.Writer) error {
	// tag::crc64[]
	p := []byte("123456789")
	for _, c := range []struct {
		name string
		poly uint64
	}{{"ISO", crc64.ISO}, {"ECMA", crc64.ECMA}} {
		h := crc64.New(crc64.MakeTable(c.poly))
		h.Write(p[:4])
		h.Write(p[4:])
		fmt.Fprintf(w, "%s: %016x\n", c.name, h.Sum64())
	}
	fmt.Fprintf(w, "CRC-64/ECMA-182: %016x\n", ecma182(p))
	fmt.Fprintln(w, "same polynomial, reversed:",
		bits.Reverse64(conventional) == crc64.ECMA)
	// end::crc64[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
