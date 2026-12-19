package main

import (
	"encoding"
	"errors"
	"fmt"
	"hash"
	"hash/crc32"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::clone[]
	h := crc32.NewIEEE()
	io.WriteString(h, "prefix")
	c, ok := h.(hash.Cloner)
	if !ok {
		return errors.New("this hash cannot be cloned")
	}
	branch, err := c.Clone()
	if err != nil {
		return err
	}
	io.WriteString(h, "A")
	io.WriteString(branch, "B")
	fmt.Fprintf(w, "prefixA: %x %08x\n", h.Sum(nil),
		crc32.ChecksumIEEE([]byte("prefixA")))
	fmt.Fprintf(w, "prefixB: %x %08x\n", branch.Sum(nil),
		crc32.ChecksumIEEE([]byte("prefixB")))
	// end::clone[]
	// tag::resume[]
	state, err := h.(encoding.BinaryMarshaler).MarshalBinary()
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "digest %d bytes, state %d bytes\n",
		h.Size(), len(state))
	resumed := crc32.NewIEEE()
	u := resumed.(encoding.BinaryUnmarshaler)
	if err := u.UnmarshalBinary(state); err != nil {
		return err
	}
	io.WriteString(resumed, "+more")
	fmt.Fprintf(w, "resumed: %x %08x\n", resumed.Sum(nil),
		crc32.ChecksumIEEE([]byte("prefixA+more")))
	other := crc32.New(crc32.MakeTable(crc32.Castagnoli))
	u = other.(encoding.BinaryUnmarshaler)
	fmt.Fprintln(w, "other table:", u.UnmarshalBinary(state))
	fmt.Fprintln(w, "cut short:", u.UnmarshalBinary(state[:5]))
	// end::resume[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
