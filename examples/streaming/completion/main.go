package main

import (
	"bufio"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
)

type shortWriter struct {
	kept []byte
	room int
}

func (s *shortWriter) Write(p []byte) (int, error) {
	n := min(len(p), s.room)
	s.kept = append(s.kept, p[:n]...)
	s.room -= n
	if n < len(p) {
		return n, errors.New("destination refused")
	}
	return n, nil
}

func run(w io.Writer) error {
	// tag::late-errors[]
	dst := &shortWriter{room: 10}
	z := gzip.NewWriter(dst)
	_, err := z.Write([]byte("oak"))
	fmt.Fprintln(w, "write:", err)
	fmt.Fprintln(w, "close:", z.Close())

	dst = &shortWriter{room: 10}
	outer := bufio.NewWriter(dst)
	z = gzip.NewWriter(outer)
	_, err = z.Write([]byte("oak"))
	fmt.Fprintln(w, "buffered write:", err)
	fmt.Fprintln(w, "buffered close:", z.Close())
	fmt.Fprintln(w, "flush:", outer.Flush(), len(dst.kept))
	// end::late-errors[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
