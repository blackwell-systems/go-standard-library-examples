package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// tag::wire-record[]
type Record struct {
	Kind  uint8
	_     [1]byte
	Count uint16
	Ready bool
	Delta int16
}

// end::wire-record[]

// tag::record-buffer[]
func encodeRecord(dst []byte, v Record) (int, error) {
	return binary.Encode(dst, binary.BigEndian, v)
}

func decodeRecord(src []byte) (Record, int, error) {
	var v Record
	n, err := binary.Decode(src, binary.BigEndian, &v)
	if err != nil {
		return Record{}, n, err
	}
	return v, n, nil
}

// end::record-buffer[]

func run(w io.Writer) error {
	v := Record{Kind: 2, Count: 300, Ready: true, Delta: -2}
	raw := make([]byte, binary.Size(v))
	n, err := encodeRecord(raw, v)
	if err != nil {
		return err
	}
	got, used, err := decodeRecord(raw[:n])
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w,
		"wire=% x bytes=%d\nkind=%d count=%d ready=%t delta=%d\n",
		raw, used, got.Kind, got.Count, got.Ready, got.Delta)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
