package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
)

// tag::tokens[]
func tokens() error {
	s := bufio.NewScanner(strings.NewReader("red\r\n\nblue"))
	for s.Scan() {
		fmt.Printf("line: %q\n", s.Text())
	}
	return s.Err()
}

// end::tokens[]

// tag::retain[]
func retain() error {
	s := bufio.NewScanner(strings.NewReader("red blue"))
	s.Split(bufio.ScanWords)
	var saved [][]byte
	for s.Scan() {
		saved = append(saved, bytes.Clone(s.Bytes()))
	}
	if err := s.Err(); err != nil {
		return err
	}
	fmt.Printf("saved: %q\n", saved)
	return nil
}

// end::retain[]

// tag::limits[]
func limit(maxSize int) error {
	s := bufio.NewScanner(strings.NewReader("abcdefghijkl\n"))
	s.Buffer(make([]byte, 0, 4), maxSize)
	for s.Scan() {
		fmt.Printf("token: %q\n", s.Text())
	}
	return s.Err()
}

// end::limits[]

func main() {
	for _, demo := range []func() error{tokens, retain} {
		if err := demo(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	fmt.Println("small limit:", limit(8))
	if err := limit(32); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
