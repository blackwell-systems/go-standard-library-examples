package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

// tag::time-codecs[]
type codec struct {
	name   string
	encode func(time.Time) ([]byte, error)
	decode func(*time.Time, []byte) error
}

var codecs = []codec{
	{"text", time.Time.MarshalText, (*time.Time).UnmarshalText},
	{"json", time.Time.MarshalJSON, (*time.Time).UnmarshalJSON},
	{"binary", time.Time.MarshalBinary, (*time.Time).UnmarshalBinary},
	{"gob", time.Time.GobEncode, (*time.Time).GobDecode},
}

// end::time-codecs[]

// tag::time-round-trip[]
func roundTrip(t time.Time, c codec) (time.Time, error) {
	b, err := c.encode(t)
	if err != nil {
		return time.Time{}, err
	}
	var decoded time.Time
	if err := c.decode(&decoded, b); err != nil {
		return time.Time{}, err
	}
	return decoded, nil
}

// end::time-round-trip[]

func run(w io.Writer) error {
	// tag::time-loss[]
	zone := time.FixedZone("example", 3661)
	original := time.Date(2026, time.March, 1, 12, 0, 0, 5, zone)
	b, err := original.MarshalText()
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%s\n", b)
	for _, c := range codecs {
		direct, err := roundTrip(original, c)
		if err != nil {
			return err
		}
		throughUTC, err := roundTrip(original.UTC(), c)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, c.name, direct.Sub(original),
			throughUTC.Sub(original))
	}
	// end::time-loss[]

	// tag::time-failures[]
	for _, c := range []struct {
		name   string
		decode func(*time.Time, []byte) error
		input  string
	}{
		{"text", (*time.Time).UnmarshalText, "tomorrow"},
		{"json", (*time.Time).UnmarshalJSON, `"tomorrow"`},
		{"null", (*time.Time).UnmarshalJSON, "null"},
		{"binary", (*time.Time).UnmarshalBinary, "\x63"},
	} {
		t := original
		err := c.decode(&t, []byte(c.input))
		fmt.Fprintf(w, "%s: error=%t zero=%t\n",
			c.name, err != nil, t.IsZero())
	}
	// end::time-failures[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
