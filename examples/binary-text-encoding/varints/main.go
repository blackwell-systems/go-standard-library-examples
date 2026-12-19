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
	raw := fields(nil, 300, -2)
	if _, err := fmt.Fprintf(w, "fields=% x\n", raw); err != nil {
		return err
	}
	count, delta, err := readFields(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "count=%d delta=%d\n", count, delta)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
