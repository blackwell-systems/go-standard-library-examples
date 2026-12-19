package main

import (
	"fmt"
	"io"
	"os"
	"unicode"
)

func run(w io.Writer) error {
	// tag::stride[]
	table := &unicode.RangeTable{
		R16: []unicode.Range16{
			{Lo: 'A', Hi: 'E', Stride: 2},
		},
		LatinOffset: 1,
	}
	for r := 'A'; r <= 'F'; r++ {
		fmt.Fprintf(w, "%c: %t\n", r, unicode.Is(table, r))
	}
	// end::stride[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
