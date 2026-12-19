package main

import (
	"fmt"
	"io"
	"log"
	"strings"
)

// tag::record[]
func readRecord(src io.Reader, limit int64) (string, error) {
	var header [1]byte
	if _, err := io.ReadFull(src, header[:]); err != nil {
		if err == io.EOF {
			return "", io.EOF
		}
		return "", fmt.Errorf("read length: %w", err)
	}
	n := int64(header[0])
	if n > limit { // <1>
		return "", fmt.Errorf("record length %d exceeds %d", n, limit)
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(src, body); err != nil { // <2>
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return "", fmt.Errorf("read body: %w", err)
	}
	return string(body), nil
}

// end::record[]

// tag::example[]
func main() {
	src := strings.NewReader("\x03cat\x03dog")
	for {
		record, err := readRecord(src, 8)
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("record=%q\n", record)
	}
	record, err := readRecord(strings.NewReader("\x04ab"), 8)
	fmt.Printf("truncated: record=%q error=%v\n", record, err)
}

// end::example[]
