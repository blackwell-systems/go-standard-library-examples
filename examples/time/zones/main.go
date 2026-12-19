package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"time"
)

// Synthetic TZif v1, not IANA data: two explicit 2026 transitions.
func syntheticLocation() (*time.Location, error) {
	b := append([]byte("TZif"), make([]byte, 16)...)
	for _, n := range []uint32{0, 0, 0, 2, 2, 8} {
		b = binary.BigEndian.AppendUint32(b, n)
	}
	for _, v := range []time.Time{
		time.Date(2026, 3, 8, 7, 0, 0, 0, time.UTC),
		time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC),
	} {
		b = binary.BigEndian.AppendUint32(b, uint32(v.Unix()))
	}
	b = append(b, 1, 0)
	for i, offset := range []int32{-18000, -14400} {
		b = binary.BigEndian.AppendUint32(b, uint32(offset))
		b = append(b, byte(i), byte(4*i))
	}
	b = append(b, "STD\x00DST\x00"...)
	return time.LoadLocationFromTZData("Example/Rules", b)
}

// tag::civil-day-length[]
func civilDayLength(t time.Time) time.Duration {
	return t.AddDate(0, 0, 1).Sub(t)
}

// end::civil-day-length[]

// tag::zone-details[]
func zoneDetails(t time.Time) (string, int, bool) {
	name, offset := t.Zone()
	return name, offset, t.IsDST()
}

// end::zone-details[]

func run(w io.Writer) error {
	loc, err := syntheticLocation()
	if err != nil {
		return err
	}
	spring := time.Date(2026, 3, 8, 0, 0, 0, 0, loc)
	fall := time.Date(2026, 11, 1, 0, 0, 0, 0, loc)
	if _, err := fmt.Fprintf(w, "spring=%s fall=%s\n",
		civilDayLength(spring), civilDayLength(fall)); err != nil {
		return err
	}
	a := time.Date(2026, 11, 1, 5, 30, 0, 0, time.UTC).In(loc)
	b := a.Add(time.Hour)
	if _, err := fmt.Fprintf(w, "fold=%s %s distinct=%t\n",
		a.Format("15:04 -07:00"), b.Format("15:04 -07:00"),
		!a.Equal(b)); err != nil {
		return err
	}
	name, offset, dst := zoneDetails(a)
	_, err = fmt.Fprintf(w, "zone=%s offset=%d dst=%t\n",
		name, offset, dst)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
