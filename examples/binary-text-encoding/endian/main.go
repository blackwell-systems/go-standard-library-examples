package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// tag::byte-interpretation[]
func interpretations(b uint8) (uint8, int8) {
	return b, int8(b)
}

// end::byte-interpretation[]

// tag::byte-order[]
func orders(value uint32) ([4]byte, [4]byte) {
	var big, little [4]byte
	binary.BigEndian.PutUint32(big[:], value)
	binary.LittleEndian.PutUint32(little[:], value)
	return big, little
}

// end::byte-order[]

// tag::append-field[]
func appendField(dst []byte, value uint16) []byte {
	return binary.BigEndian.AppendUint16(dst, value)
}

// end::append-field[]

func run(w io.Writer) error {
	u, s := interpretations(0xB6)
	if _, err := fmt.Fprintf(w, "%08b = %d unsigned, %d signed\n",
		u, u, s); err != nil {
		return err
	}
	big, little := orders(0x01020304)
	if _, err := fmt.Fprintf(w, "big=% x little=% x\n",
		big, little); err != nil {
		return err
	}
	field := appendField([]byte{0xA5}, 0x1234)
	_, err := fmt.Fprintf(w, "prefix and field=% x\n", field)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
