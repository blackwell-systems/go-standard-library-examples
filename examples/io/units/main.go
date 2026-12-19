package main

import (
	"fmt"
	"io"
	"log"
	"strings"
)

// tag::bytes[]
func readBytes(r io.ByteScanner) error {
	b, err := r.ReadByte()
	if err != nil {
		return err
	}
	fmt.Printf("first byte: %02x\n", b)
	if err := r.UnreadByte(); err != nil {
		return err
	}
	for {
		b, err := r.ReadByte()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		fmt.Printf("byte: %02x\n", b)
	}
}

// end::bytes[]

// tag::runes[]
func readRunes(r io.RuneScanner) error {
	ch, size, err := r.ReadRune()
	if err != nil {
		return err
	}
	fmt.Printf("first rune: %U size=%d\n", ch, size)
	if err := r.UnreadRune(); err != nil {
		return err
	}
	for {
		ch, size, err := r.ReadRune()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		fmt.Printf("rune: %U size=%d\n", ch, size)
	}
}

// end::runes[]

func main() {
	const input = "\u00e9A"
	if err := readBytes(strings.NewReader(input)); err != nil {
		log.Fatal(err)
	}
	if err := readRunes(strings.NewReader(input)); err != nil {
		log.Fatal(err)
	}
}
