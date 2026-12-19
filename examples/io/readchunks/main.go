package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"testing/iotest"
)

// tag::reader[]
func readChunks(r io.Reader, w io.Writer) error {
	buf := make([]byte, 4)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			if _, e := fmt.Fprintf(w, "%q\n", buf[:n]); e != nil {
				return e
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// end::reader[]

// tag::example[]
func main() {
	const input = "Go library"
	fmt.Println("ordinary:")
	r := strings.NewReader(input)
	if err := readChunks(r, os.Stdout); err != nil {
		log.Fatal(err)
	}
	fmt.Println("short:")
	short := iotest.HalfReader(strings.NewReader(input))
	if err := readChunks(short, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

// end::example[]
