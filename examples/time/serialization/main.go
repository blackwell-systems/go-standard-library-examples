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

func fixed(offset int) time.Time {
	return time.Date(2026, time.March, 1, 12, 0, 0, 5,
		time.FixedZone("example", offset))
}

func run(w io.Writer) error {
	original := fixed(3661)
	b, err := original.MarshalJSON()
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "json=%s\n", b); err != nil {
		return err
	}
	for _, c := range codecs {
		got, err := roundTrip(original, c)
		if err != nil {
			return err
		}
		_, offset := got.Zone()
		if _, err := fmt.Fprintf(w, "%s equal=%t shift=%s offset=%d\n",
			c.name, got.Equal(original), got.Sub(original), offset); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
