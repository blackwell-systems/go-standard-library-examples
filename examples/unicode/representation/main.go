package main

import (
	"fmt"
	"io"
	"os"
	"unicode/utf16"
	"unicode/utf8"
)

func run(w io.Writer) error {
	// tag::measure[]
	for _, s := range []string{"\u00e9", "e\u0301", "\U0001f600"} {
		fmt.Fprintf(w, "%+q: % x\n", s, s)
		fmt.Fprintf(w, "  bytes=%d runes=%d units=%d\n",
			len(s), utf8.RuneCountInString(s),
			len(utf16.Encode([]rune(s))))
	}
	fmt.Fprintln(w, "equal:", "\u00e9" == "e\u0301")
	// end::measure[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
