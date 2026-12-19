package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

func run(w io.Writer) error {
	// tag::negative-epoch[]
	var zero time.Time
	epoch := time.Unix(0, 0).UTC()
	fmt.Fprintln(w, "zero:", zero.Format(time.RFC3339), zero.IsZero())
	fmt.Fprintln(w, "epoch:", epoch.Format(time.RFC3339), epoch.IsZero())

	t := epoch.Add(-time.Nanosecond)
	fmt.Fprintf(w, "instant: seconds=%d fraction=%d ms=%d us=%d\n",
		t.Unix(), t.Nanosecond(), t.UnixMilli(), t.UnixMicro())
	d := t.Sub(epoch)
	fmt.Fprintf(w, "duration: ns=%d ms=%d us=%d\n",
		d.Nanoseconds(), d.Milliseconds(), d.Microseconds())
	// end::negative-epoch[]

	// tag::normalized-components[]
	civil := time.Date(2026, time.February, 30, 0, 0, 0, 0, time.UTC)
	instant := time.Unix(-1, 1500000000).UTC()
	fmt.Fprintln(w, "date:", civil.Format(time.DateOnly))
	fmt.Fprintln(w, "unix:", instant.Format(time.RFC3339Nano))
	// end::normalized-components[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
