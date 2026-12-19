package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

// tag::append-timestamp[]
func appendTimestamp(dst []byte, t time.Time) []byte {
	dst = append(dst, "at="...)
	return t.UTC().AppendFormat(dst, time.RFC3339Nano)
}

// end::append-timestamp[]

// tag::layout-fractions[]
func fractions(t time.Time) (string, string) {
	return t.Format("15:04:05.000"), t.Format("15:04:05.999")
}

// end::layout-fractions[]

func run(w io.Writer) error {
	t := time.Date(2026, 3, 1, 12, 4, 5, 120000000, time.UTC)
	fixed, trimmed := fractions(t)
	if _, err := fmt.Fprintf(w, "fixed=%s trimmed=%s\n",
		fixed, trimmed); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, string(appendTimestamp(nil, t))); err != nil {
		return err
	}
	a := t.Truncate(time.Second)
	b := a.Add(time.Nanosecond)
	_, err := fmt.Fprintf(w, "chronological=%t lexical=%t\n",
		a.Before(b), a.Format(time.RFC3339Nano) < b.Format(time.RFC3339Nano))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
