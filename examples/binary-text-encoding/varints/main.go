package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// tag::varint-fields[]
func fields(dst []byte, count uint64, delta int64) []byte {
	dst = binary.AppendUvarint(dst, count)
	return binary.AppendVarint(dst, delta)
}

// end::varint-fields[]

// tag::varint-read[]
func readFields(r io.ByteReader) (uint64, int64, error) {
	count, err := binary.ReadUvarint(r)
	if err != nil {
		return 0, 0, err
	}
	delta, err := binary.ReadVarint(r)
	if err != nil {
		return 0, 0, err
	}
	return count, delta, nil
}

// end::varint-read[]

func run(w io.Writer) error {
	// tag::varint-use[]
	raw := fields(nil, 300, -2)
	fmt.Fprintf(w, "fields=% x\n", raw)
	count, delta, err := readFields(bytes.NewReader(raw))
	fmt.Fprintf(w, "count=%d delta=%d %v\n", count, delta, err)

	value, n := binary.Uvarint(raw[:1])
	fmt.Fprintf(w, "slice ac:     %d count=%d\n", value, n)
	value, err = binary.ReadUvarint(bytes.NewReader(raw[:1]))
	fmt.Fprintf(w, "reader ac:    %d %v\n", value, err)
	value, n = binary.Uvarint([]byte{0x80, 0x00})
	fmt.Fprintf(w, "slice 80 00:  %d count=%d\n", value, n)
	// end::varint-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
