package main

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::snapshot[]
	h := crc32.NewIEEE()
	io.WriteString(h, "abc")
	fmt.Fprintf(w, "abc:     %x\n", h.Sum(nil))
	fmt.Fprintf(w, "id:+abc: %x\n", h.Sum([]byte("id:")))
	io.WriteString(h, "def")
	fmt.Fprintf(w, "abcdef:  %x %08x\n", h.Sum(nil),
		crc32.ChecksumIEEE([]byte("abcdef")))
	h.Reset()
	io.WriteString(h, "123456789")
	fmt.Fprintf(w, "number:        %08x\n", h.Sum32())
	fmt.Fprintf(w, "Sum:           % x\n", h.Sum(nil))
	fmt.Fprintf(w, "little-endian: % x\n",
		binary.LittleEndian.AppendUint32(nil, h.Sum32()))
	// end::snapshot[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
