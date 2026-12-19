package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

// tag::month-policy[]
func monthsAfter(t time.Time, n int) time.Time {
	year, month, day := t.Date()
	hour, minute, second := t.Clock()
	month += time.Month(n)
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return time.Date(year, month, min(day, last),
		hour, minute, second, t.Nanosecond(), t.Location())
}

// end::month-policy[]

// tag::civil-day[]
func startOfCivilDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// end::civil-day[]

func run(w io.Writer) error {
	// tag::month-policy-use[]
	t := time.Date(2026, time.January, 31, 12, 0, 0, 0, time.UTC)
	for n := 1; n <= 3; n++ {
		fmt.Fprintln(w, t.AddDate(0, n, 0).Format(time.DateOnly),
			monthsAfter(t, n).Format(time.DateOnly))
	}
	// end::month-policy-use[]

	// tag::civil-day-use[]
	india := time.FixedZone("IST", 5*60*60+30*60)
	local := time.Date(2026, 3, 1, 12, 10, 0, 0, india)
	for _, t := range []time.Time{
		local.Truncate(time.Hour),
		local.Truncate(24 * time.Hour),
		startOfCivilDay(local),
	} {
		fmt.Fprintln(w, t.Format(time.DateTime))
	}
	// end::civil-day-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
