package main

import (
	"fmt"
	"io"
	"os"
	"unicode"
)

// tag::category[]
func category(name string) (*unicode.RangeTable, bool) {
	if canonical, ok := unicode.CategoryAliases[name]; ok {
		name = canonical
	}
	table, ok := unicode.Categories[name]
	return table, ok
}

// end::category[]

// tag::stride[]
func sampleRange() *unicode.RangeTable {
	return &unicode.RangeTable{
		R16: []unicode.Range16{
			{Lo: 'A', Hi: 'E', Stride: 2},
		},
		LatinOffset: 1,
	}
}

// end::stride[]

// tag::grammar[]
func asciiDigit(r rune) bool {
	return '0' <= r && r <= '9'
}

// end::grammar[]

func run(w io.Writer) error {
	tab, ok := category("Uppercase_Letter")
	if !ok {
		return fmt.Errorf("missing category")
	}
	if _, err := fmt.Fprintf(w, "alias: %t\n", unicode.Is(tab, 'A')); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "stride A B E: %t %t %t\n",
		unicode.Is(sampleRange(), 'A'), unicode.Is(sampleRange(), 'B'),
		unicode.Is(sampleRange(), 'E')); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Arabic digit: %t ASCII: %t\n",
		unicode.IsDigit('\u0663'), asciiDigit('\u0663')); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "NBSP space=%t graphic=%t print=%t pattern=%t\n",
		unicode.IsSpace('\u00a0'), unicode.IsGraphic('\u00a0'),
		unicode.IsPrint('\u00a0'), unicode.Is(unicode.Pattern_White_Space, '\u00a0'))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
