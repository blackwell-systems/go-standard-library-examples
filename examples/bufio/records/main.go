package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

const input = "abcdefghijklmnopq\nlast"

// tag::fragments[]
func fragments() error {
	r := bufio.NewReaderSize(strings.NewReader(input), 16)
	for {
		p, err := r.ReadSlice('\n')
		fmt.Printf("fragment: %q %v\n", p, err)
		switch err {
		case nil, bufio.ErrBufferFull:
			continue
		case io.EOF:
			return nil
		default:
			return err
		}
	}
}

// end::fragments[]

// tag::records[]
func records() error {
	r := bufio.NewReaderSize(strings.NewReader(input), 16)
	p, err := r.ReadBytes('\n')
	if err != nil {
		return err
	}
	fmt.Printf("record: %q\n", p)
	tail, err := r.ReadString('\n')
	fmt.Printf("tail: %q %v\n", tail, err)
	if err != nil && err != io.EOF {
		return err
	}
	return nil
}

// end::records[]

func main() {
	for _, demo := range []func() error{fragments, records} {
		if err := demo(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
