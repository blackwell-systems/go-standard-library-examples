package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"time"
)

func run(w io.Writer) error {
	// tag::instant-key[]
	a := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	b := a.In(time.FixedZone("west", -5*60*60))
	fmt.Fprintln(w, "Equal:", a.Equal(b), "operator:", a == b,
		"Compare:", a.Compare(b))

	raw := map[time.Time]string{a: "a", b: "b"}
	keys := map[time.Time]string{a.UTC(): "a"}
	keys[b.UTC()] = "b"
	fmt.Fprintln(w, "raw:", len(raw), "normalized:", len(keys),
		"value:", keys[a])
	// end::instant-key[]

	// tag::instant-order[]
	values := []time.Time{a.Add(time.Second), b, a}
	sorted := slices.Clone(values)
	slices.SortStableFunc(sorted, func(x, y time.Time) int {
		return x.UTC().Compare(y.UTC())
	})
	for _, t := range sorted {
		fmt.Fprintln(w, t.Format("15:04:05 -07:00"))
	}
	// end::instant-order[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
