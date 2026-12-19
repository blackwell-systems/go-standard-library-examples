package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"unsafe"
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
	// tag::record-use[]
	v := Record{Kind: 2, Count: 300, Ready: true, Delta: -2}
	raw := make([]byte, binary.Size(v))
	if _, err := encodeRecord(raw, v); err != nil {
		return err
	}
	fmt.Fprintf(w, "% x\n", raw)
	fmt.Fprintf(w, "encoded=%d in memory=%d\n",
		len(raw), unsafe.Sizeof(v))

	raw[1], raw[4] = 0xFF, 7
	got, n, err := decodeRecord(raw)
	fmt.Fprintf(w, "used=%d kind=%d count=%d ready=%t delta=%d %v\n",
		n, got.Kind, got.Count, got.Ready, got.Delta, err)
	// end::record-use[]

	// tag::record-errors[]
	_, _, err = decodeRecord(raw[:6])
	fmt.Fprintln(w, "slice of six: ", err)
	r := bytes.NewReader(raw[:6])
	err = binary.Read(r, binary.BigEndian, &got)
	fmt.Fprintln(w, "reader of six:", err)

	fmt.Fprintln(w, "size of an int:", binary.Size(300))
	out, err := binary.Append([]byte{0xA5}, binary.BigEndian, 300)
	fmt.Fprintf(w, "prefix kept: %t\n%v\n", len(out) > 0, err)
	// end::record-errors[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
