package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

func run(w io.Writer) error {
	// tag::parse-defaults[]
	east := time.FixedZone("east", 60*60)
	for _, in := range []struct{ layout, value string }{
		{"2006-01-02 15:04", "2026-03-01 12:00"},
		{"2006-01-02 15:04 -07:00", "2026-03-01 12:00 -05:00"},
		{"2006-01-02 15:04 MST", "2026-03-01 12:00 XYZ"},
		{"15:04", "09:30"},
	} {
		a, err := time.Parse(in.layout, in.value)
		if err != nil {
			return err
		}
		b, err := time.ParseInLocation(in.layout, in.value, east)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s: %s %s\n", in.value,
			a.UTC().Format(time.RFC3339), b.UTC().Format(time.RFC3339))
	}
	// end::parse-defaults[]

	// tag::parse-error[]
	for _, s := range []string{"2026-3-01", "2026-02-30"} {
		_, err := time.Parse(time.DateOnly, s)
		if detail, ok := errors.AsType[*time.ParseError](err); ok {
			fmt.Fprintf(w, "%s: layout %q, value %q, message %q\n",
				detail.Value, detail.LayoutElem, detail.ValueElem,
				detail.Message)
		}
	}
	// end::parse-error[]

	// tag::parse-boundary[]
	for _, s := range []string{
		"2026-03-01T01:04:05Z",
		"2026-03-01T1:04:05Z",
		"2026-03-01T01:04:05,5Z",
		"2026-03-01T01:04:05+24:00",
		"2026-03-01T01:04:05+00:60",
		"2026-03-01t01:04:05z",
		"2026-12-31T23:59:60Z",
	} {
		_, err := time.Parse(time.RFC3339, s)
		var decoded time.Time
		textErr := decoded.UnmarshalText([]byte(s))
		fmt.Fprintln(w, s, err == nil, textErr == nil)
	}
	// end::parse-boundary[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
