package main

import (
	"fmt"
	"io"
	"os"
	"uuid"
)

// tag::generated-shape[]
func shape(id uuid.UUID) (version, variant byte) {
	return id[6] >> 4, id[8] >> 6
}

// end::generated-shape[]

// tag::v7-timestamp[]
func unixMillis(id uuid.UUID) (uint64, bool) {
	version, variant := shape(id)
	if version != 7 || variant != 2 {
		return 0, false
	}
	var ms uint64
	for _, b := range id[:6] {
		ms = ms<<8 | uint64(b)
	}
	return ms, true
}

// end::v7-timestamp[]

func run(w io.Writer) error {
	for _, tc := range []struct {
		name string
		id   uuid.UUID
	}{
		{"New", uuid.New()},
		{"NewV4", uuid.NewV4()},
		{"NewV7", uuid.NewV7()},
	} {
		v, variant := shape(tc.id)
		back, err := uuid.Parse(tc.id.String())
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%s version=%d variant=%02b roundtrip=%t\n",
			tc.name, v, variant, back == tc.id); err != nil {
			return err
		}
	}
	// Fixed RFC 9562 Appendix A.6 test vector, not generated now.
	fixed := uuid.MustParse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	ms, ok := unixMillis(fixed)
	_, err := fmt.Fprintf(w, "fixed unix milliseconds=%d valid=%t\n", ms, ok)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
