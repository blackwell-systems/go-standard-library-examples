package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

// tag::month-policy[]
func nextMonthClamped(t time.Time) time.Time {
	y, m, d := t.Date()
	h, min, s := t.Clock()
	last := time.Date(y, m+2, 0, 0, 0, 0, 0, time.UTC).Day()
	if d > last {
		d = last
	}
	loc := t.Location()
	return time.Date(y, m+1, d, h, min, s, t.Nanosecond(), loc)
}

// end::month-policy[]

// tag::absolute-rounding[]
func startOfCivilDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// end::absolute-rounding[]

func run(w io.Writer) error {
	t := time.Date(2026, time.January, 31, 12, 0, 0, 0, time.UTC)
	if _, err := fmt.Fprintf(w, "normalized=%s clamped=%s\n",
		t.AddDate(0, 1, 0).Format(time.DateOnly),
		nextMonthClamped(t).Format(time.DateOnly)); err != nil {
		return err
	}
	loc := time.FixedZone("east", 19800)
	local := time.Date(2026, 3, 1, 12, 10, 0, 0, loc)
	_, err := fmt.Fprintf(w, "truncated=%s civil-start=%s\n",
		local.Truncate(time.Hour).Format(time.TimeOnly),
		startOfCivilDay(local).Format(time.TimeOnly))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
