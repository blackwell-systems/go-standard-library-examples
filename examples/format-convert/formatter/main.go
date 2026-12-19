package main

import (
	"fmt"
	"io"
	"os"
)

// tag::formatter[]
type traced int

func (r traced) Format(s fmt.State, verb rune) {
	width, hasWidth := s.Width()
	prec, hasPrec := s.Precision()
	fmt.Fprintf(s, "%s value=%d width=%d/%t precision=%d/%t plus=%t",
		fmt.FormatString(s, verb), int(r), width, hasWidth,
		prec, hasPrec, s.Flag('+'))
}

// end::formatter[]

// tag::delegate[]
type ticket int

func (t ticket) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v', 's':
		text := fmt.Sprintf("T-%d", int(t))
		fmt.Fprintf(s, fmt.FormatString(s, 's'), text)
	default:
		fmt.Fprintf(s, fmt.FormatString(s, verb), int(t))
	}
}

// end::delegate[]

func run(w io.Writer) error {
	fmt.Fprintf(w, "%+8.2v\n", traced(7))
	fmt.Fprintf(w, "|%6v|%-6v|%04d|\n", ticket(7), ticket(7), ticket(7))
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
