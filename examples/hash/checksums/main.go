package main

import (
	"fmt"
	"hash/adler32"
	"hash/crc32"
	"io"
	"os"
)

// tag::bitwise[]
func bitwise(p []byte, poly uint32) uint32 {
	crc := ^uint32(0)
	for _, b := range p {
		crc ^= uint32(b)
		for range 8 {
			low := crc & 1
			crc >>= 1
			if low == 1 {
				crc ^= poly
			}
		}
	}
	return ^crc
}

// end::bitwise[]

func run(w io.Writer) error {
	// tag::vectors[]
	p := []byte("123456789")
	fmt.Fprintf(w, "Adler-32 %08x\n", adler32.Checksum(p))
	for _, c := range []struct {
		name string
		poly uint32
	}{
		{"IEEE", crc32.IEEE},
		{"Castagnoli", crc32.Castagnoli},
		{"Koopman", crc32.Koopman},
		{"0x04c11db7", 0x04c11db7},
	} {
		tab := crc32.MakeTable(c.poly)
		parts := crc32.Update(0, tab, p[:4])
		parts = crc32.Update(parts, tab, p[4:])
		fmt.Fprintf(w, "%s %08x in parts %08x by bits %08x\n",
			c.name, crc32.Checksum(p, tab), parts,
			bitwise(p, c.poly))
	}
	// end::vectors[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
