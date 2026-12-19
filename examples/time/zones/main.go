package main

import (
	"fmt"
	"io"
	"os"
	"time"

	_ "time/tzdata"
)

func run(w io.Writer) error {
	// tag::zone-details[]
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		return err
	}
	t := time.Date(2026, time.July, 1, 12, 0, 0, 0, loc)
	name, offset := t.Zone()
	fmt.Fprintln(w, name, offset, t.IsDST())
	start, end := t.ZoneBounds()
	fmt.Fprintln(w, start.Format(time.RFC3339), end.Format(time.RFC3339))
	// end::zone-details[]

	// tag::civil-day-length[]
	spring := time.Date(2026, time.March, 8, 0, 0, 0, 0, loc)
	fall := time.Date(2026, time.November, 1, 0, 0, 0, 0, loc)
	fmt.Fprintln(w, spring.AddDate(0, 0, 1).Sub(spring),
		fall.AddDate(0, 0, 1).Sub(fall))

	missing := time.Date(2026, time.March, 8, 2, 30, 0, 0, loc)
	fmt.Fprintln(w, "02:30 exists:",
		missing.Hour() == 2 && missing.Minute() == 30)

	first := time.Date(2026, time.November, 1, 5, 30, 0, 0, time.UTC)
	second := first.Add(time.Hour)
	fmt.Fprintln(w, first.In(loc).Format("15:04 -07:00 MST"))
	fmt.Fprintln(w, second.In(loc).Format("15:04 -07:00 MST"))
	// end::civil-day-length[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
