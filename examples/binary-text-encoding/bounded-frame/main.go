package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

const maxPayload = 1024

var errTooLarge = errors.New("frame exceeds payload limit")

// tag::bounded-read[]
func readFrame(r io.Reader) ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint32(header[:])
	if size > maxPayload {
		return nil, errTooLarge
	}
	payload := make([]byte, int(size))
	if _, err := io.ReadFull(r, payload); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	return payload, nil
}

// end::bounded-read[]

// tag::bounded-append[]
func appendFrame(dst, payload []byte) ([]byte, error) {
	if len(payload) > maxPayload {
		return dst, errTooLarge
	}
	dst = binary.BigEndian.AppendUint32(dst, uint32(len(payload)))
	return append(dst, payload...), nil
}

// end::bounded-append[]

// tag::bounded-use[]
func printFrames(w io.Writer, r io.Reader) {
	for {
		payload, err := readFrame(r)
		if err != nil {
			fmt.Fprintln(w, "stopped:", err)
			return
		}
		fmt.Fprintf(w, "payload=%q\n", payload)
	}
}

// end::bounded-use[]

func run(w io.Writer) error {
	raw, err := appendFrame(nil, []byte("go"))
	if err != nil {
		return err
	}
	raw, err = appendFrame(raw, []byte("io"))
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "% x\n", raw)
	printFrames(w, bytes.NewReader(raw))
	printFrames(w, bytes.NewReader(raw[:len(raw)-1]))
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
