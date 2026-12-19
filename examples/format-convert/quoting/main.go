package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::policies[]
func policies(text string) [3]string {
	return [3]string{
		strconv.Quote(text),
		strconv.QuoteToASCII(text),
		strconv.QuoteToGraphic(text),
	}
}

// end::policies[]

func run(w io.Writer) error {
	for _, q := range policies("é\u00a0\n\xff") {
		fmt.Fprintln(w, q)
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
