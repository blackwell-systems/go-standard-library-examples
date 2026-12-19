package main

import (
	"bytes"
	"encoding"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
)

var errToken = errors.New("invalid versioned token")

// tag::representation-type[]
type Token struct {
	Payload []byte
}

var (
	_ encoding.BinaryMarshaler   = Token{}
	_ encoding.BinaryAppender    = Token{}
	_ encoding.BinaryUnmarshaler = (*Token)(nil)
	_ encoding.TextMarshaler     = Token{}
	_ encoding.TextAppender      = Token{}
	_ encoding.TextUnmarshaler   = (*Token)(nil)
)

// end::representation-type[]

// tag::binary-methods[]
func (v Token) MarshalBinary() ([]byte, error) {
	return v.AppendBinary(nil)
}

func (v Token) AppendBinary(dst []byte) ([]byte, error) {
	if len(v.Payload) != 2 {
		return dst, errToken
	}
	dst = append(dst, 1)
	return append(dst, v.Payload...), nil
}

func (v *Token) UnmarshalBinary(data []byte) error {
	if len(data) != 3 || data[0] != 1 {
		return errToken
	}
	v.Payload = bytes.Clone(data[1:])
	return nil
}

// end::binary-methods[]

// tag::text-methods[]
func (v Token) MarshalText() ([]byte, error) {
	return v.AppendText(nil)
}

func (v Token) AppendText(dst []byte) ([]byte, error) {
	if len(v.Payload) != 2 {
		return dst, errToken
	}
	dst = append(dst, "v1:"...)
	return hex.AppendEncode(dst, v.Payload), nil
}

func (v *Token) UnmarshalText(text []byte) error {
	if len(text) != 7 || !bytes.HasPrefix(text, []byte("v1:")) {
		return errToken
	}
	raw, err := hex.DecodeString(string(text[3:]))
	if err != nil {
		return err
	}
	v.Payload = raw
	return nil
}

// end::text-methods[]

func run(w io.Writer) error {
	v := Token{Payload: []byte{0xAB, 0xCD}}
	binary, err := v.MarshalBinary()
	if err != nil {
		return err
	}
	text, err := v.MarshalText()
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "binary=% x text=%s\n", binary, text)

	// tag::representation-use[]
	line, err := v.AppendText([]byte("token="))
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%s\n", line)

	var got Token
	err = got.UnmarshalBinary([]byte{1, 0x12, 0x34})
	fmt.Fprintf(w, "version 1: % x %v\n", got.Payload, err)
	err = got.UnmarshalBinary([]byte{2, 0x56, 0x78})
	fmt.Fprintf(w, "version 2: % x %v\n", got.Payload, err)
	err = got.UnmarshalText([]byte("v1:ABCD"))
	fmt.Fprintf(w, "uppercase: % x %v\n", got.Payload, err)
	// end::representation-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
