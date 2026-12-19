package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func run(w io.Writer) error {
	// tag::monotonic-suffix[]
	now := time.Now()
	for _, c := range []struct {
		name string
		t    time.Time
	}{
		{"Now", now},
		{"Add", now.Add(time.Hour)},
		{"AddDate", now.AddDate(0, 0, 1)},
		{"UTC", now.UTC()},
		{"Round(0)", now.Round(0)},
	} {
		monotonic := strings.Contains(c.t.String(), " m=")
		fmt.Fprintln(w, c.name, monotonic)
	}
	wall := now.Round(0)
	fmt.Fprintln(w, "operator:", now == wall, "Equal:", now.Equal(wall))
	// end::monotonic-suffix[]

	// tag::elapsed-budget[]
	start := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	deadline := start.Add(time.Second)
	for _, elapsed := range []time.Duration{
		400 * time.Millisecond,
		750 * time.Millisecond,
		2 * time.Second,
	} {
		now := start.Add(elapsed)
		left := deadline.Sub(now)
		fmt.Fprintln(w, "elapsed:", now.Sub(start),
			"difference:", left, "remaining:", max(0, left))
	}
	// end::elapsed-budget[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
