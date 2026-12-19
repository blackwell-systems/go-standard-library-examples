package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

// tag::parse-boundary[]
func accepted(s string) (parse, text bool) {
	_, err := time.Parse(time.RFC3339, s)
	var decoded time.Time
	return err == nil, decoded.UnmarshalText([]byte(s)) == nil
}

// end::parse-boundary[]

type input struct {
	name string
	text string
}

var inputs = []input{
	{"canonical", "2026-03-01T01:04:05Z"},
	{"one-digit hour", "2026-03-01T1:04:05Z"},
	{"comma fraction", "2026-03-01T01:04:05,5Z"},
	{"24-hour offset", "2026-03-01T01:04:05+24:00"},
	{"60-minute offset", "2026-03-01T01:04:05+00:60"},
	{"lowercase", "2026-03-01t01:04:05z"},
	{"space separator", "2026-03-01 01:04:05Z"},
}

// tag::parse-error[]
func errorFields(s string) (layout, value string, ok bool) {
	_, err := time.Parse(time.DateOnly, s)
	var detail *time.ParseError
	if errors.As(err, &detail) {
		return detail.Layout, detail.Value, true
	}
	return "", "", false
}

// end::parse-error[]

func run(w io.Writer) error {
	for _, tc := range inputs {
		parse, text := accepted(tc.text)
		if _, err := fmt.Fprintf(w, "%s parse=%t text=%t\n",
			tc.name, parse, text); err != nil {
			return err
		}
	}
	layout, value, ok := errorFields("not-a-date")
	_, err := fmt.Fprintf(w, "parse-error=%t layout=%s value=%s\n",
		ok, layout, value)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
