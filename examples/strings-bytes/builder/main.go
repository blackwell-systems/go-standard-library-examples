package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::build[]
func build(parts []string) string {
	var b strings.Builder
	b.Grow(16)
	for i, part := range parts {
		if i > 0 {
			b.WriteByte(':')
		}
		b.WriteString(part)
	}
	b.WriteRune('✓')
	return b.String()
}

// end::build[]

// tag::snapshot[]
func snapshots() (string, string, string) {
	var b strings.Builder
	b.WriteString("one")
	first := b.String()
	b.WriteString(":two")
	second := b.String()
	b.Reset()
	b.WriteString("new")
	return first, second, b.String()
}

// end::snapshot[]

func run(w io.Writer) error {
	a, b, c := snapshots()
	_, err := fmt.Fprintf(w, "built: %s\nsnapshots: %s %s %s\n",
		build([]string{"a", "b"}), a, b, c)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
