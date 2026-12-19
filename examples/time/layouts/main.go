package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

func run(w io.Writer) error {
	// tag::literal-zone[]
	west := time.FixedZone("west", -5*60*60)
	t := time.Date(2026, 3, 1, 7, 4, 5, 120000000, west)
	fmt.Fprintln(w, t.Format("2006-01-02T15:04:05Z"))
	fmt.Fprintln(w, t.Format("2006-01-02T15:04:05Z07:00"))
	fmt.Fprintln(w, t.UTC().Format("2006-01-02T15:04:05Z07:00"))
	// end::literal-zone[]

	// tag::layout-fractions[]
	whole := t.Truncate(time.Second)
	for _, v := range []time.Time{t, whole} {
		fmt.Fprintln(w, v.Format("15:04:05.000"), v.Format("15:04:05.999"))
	}
	// end::layout-fractions[]

	// tag::append-timestamp[]
	line := []byte("id=7 at=")
	line = t.UTC().AppendFormat(line, time.RFC3339Nano)
	fmt.Fprintf(w, "%s\n", line)

	earlier := whole.UTC().Format(time.RFC3339Nano)
	later := whole.UTC().Add(time.Nanosecond).Format(time.RFC3339Nano)
	fmt.Fprintln(w, earlier, "<", later, earlier < later)
	// end::append-timestamp[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
