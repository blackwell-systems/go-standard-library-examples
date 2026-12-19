package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"time"
)

// tag::instant-key[]
func instantKey(t time.Time) time.Time {
	return t.UTC()
}

// end::instant-key[]

// tag::instant-order[]
func ordered(instants []time.Time) []time.Time {
	out := slices.Clone(instants)
	slices.SortStableFunc(out, func(a, b time.Time) int {
		return instantKey(a).Compare(instantKey(b))
	})
	return out
}

// end::instant-order[]

func run(w io.Writer) error {
	a := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	b := a.In(time.FixedZone("east", 3600))
	raw := map[time.Time]string{a: "a", b: "b"}
	keys := map[time.Time]string{instantKey(a): "a", instantKey(b): "b"}
	if _, err := fmt.Fprintf(w,
		"equal=%t operator=%t compare=%d raw-keys=%d instant-keys=%d\n",
		a.Equal(b), a == b, a.Compare(b), len(raw), len(keys)); err != nil {
		return err
	}
	values := ordered([]time.Time{a.Add(time.Second), b, a})
	_, err := fmt.Fprintf(w, "sorted=%t ties-preserved=%t\n",
		values[0].Before(values[2]), values[0] == b && values[1] == a)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
