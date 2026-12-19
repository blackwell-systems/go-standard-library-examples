package main

import (
	"bytes"
	"fmt"
	"io"
	"iter"
	"os"
	"strings"
)

// tag::count[]
func count(seq iter.Seq[string]) int {
	n := 0
	for range seq {
		n++
	}
	return n
}

// end::count[]

// tag::first-line[]
func firstLine(s string) string {
	for line := range strings.Lines(s) {
		return line
	}
	return ""
}

// end::first-line[]

// tag::retain[]
func retain(s []byte) []byte {
	for field := range bytes.FieldsSeq(s) {
		return bytes.Clone(field)
	}
	return nil
}

// end::retain[]

func run(w io.Writer) error {
	const text = "a b c"
	seq := strings.SplitSeq(text, " ")
	first := count(seq)
	fresh := count(strings.SplitSeq(text, " "))
	s := []byte("one two")
	saved := retain(s)
	s[0] = 'O'
	_, err := fmt.Fprintf(w, "fresh counts: %d %d\nline: %q\n"+
		"retained: %s source: %s\n", first, fresh,
		firstLine("one\ntwo"), saved, s)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
