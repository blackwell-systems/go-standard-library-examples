package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func run(w io.Writer) error {
	// tag::build[]
	parts := []string{"a", "b"}
	var b strings.Builder
	for i, part := range parts {
		if i > 0 {
			b.WriteByte(':')
		}
		b.WriteString(part)
	}
	b.WriteRune('✓')
	fmt.Fprintf(&b, " (%d parts)", len(parts))
	fmt.Fprintf(w, "%+q len=%d\n", b.String(), b.Len())
	// end::build[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
