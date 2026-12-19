package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::readAhead[]
func readAhead() error {
	source := strings.NewReader("header:payload")
	r := bufio.NewReaderSize(source, 16)
	prefix, err := r.Peek(7)
	if err != nil {
		return err
	}
	fmt.Printf("peek: %q\n", prefix)
	fmt.Println("buffered:", r.Buffered(), "source:", source.Len())
	if _, err := r.Discard(7); err != nil {
		return err
	}
	body, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	fmt.Printf("body: %q\n", body)
	return nil
}

// end::readAhead[]

// tag::partial[]
func partial() {
	r := bufio.NewReaderSize(&chunkReader{data: "abcdef"}, 16)
	p := make([]byte, 4)
	n, err := r.Read(p)
	fmt.Printf("read: %q %v\n", p[:n], err)
	n, err = io.ReadFull(r, p)
	fmt.Printf("full: %q %v\n", p[:n], err)
}

// end::partial[]

type chunkReader struct{ data string }

func (r *chunkReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	n := copy(p[:min(len(p), 2)], r.data)
	r.data = r.data[n:]
	return n, nil
}

func main() {
	if err := readAhead(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	partial()
}
