package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

// tag::negative-epoch[]
func negativeEpoch() (int64, int, int64, int64) {
	t := time.Unix(0, -1).UTC()
	return t.Unix(), t.Nanosecond(), t.UnixMilli(), t.UnixMicro()
}

// end::negative-epoch[]

// tag::normalized-components[]
func normalizedComponents() (time.Time, time.Time) {
	civil := time.Date(2026, time.February, 30, 0, 0, 0, 0, time.UTC)
	instant := time.Unix(-1, 1500000000).UTC()
	return civil, instant
}

// end::normalized-components[]

func run(w io.Writer) error {
	var zero time.Time
	epoch := time.Unix(0, 0).UTC()
	if _, err := fmt.Fprintf(w, "zero=%t epoch-zero=%t equal=%t\n",
		zero.IsZero(), epoch.IsZero(), zero.Equal(epoch)); err != nil {
		return err
	}
	s, ns, ms, us := negativeEpoch()
	if _, err := fmt.Fprintf(w, "seconds=%d fraction=%d ms=%d us=%d\n",
		s, ns, ms, us); err != nil {
		return err
	}
	civil, instant := normalizedComponents()
	_, err := fmt.Fprintf(w, "date=%s instant=%s\n",
		civil.Format(time.DateOnly), instant.Format(time.RFC3339Nano))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
