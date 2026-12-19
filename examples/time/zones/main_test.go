package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"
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

func civilDayLength(t time.Time) time.Duration {
	return t.AddDate(0, 0, 1).Sub(t)
}

func TestTransitions(t *testing.T) {
	supplied, err := syntheticLocation()
	if err != nil {
		t.Fatal(err)
	}
	named, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, loc := range []*time.Location{supplied, named} {
		checkTransitions(t, loc)
	}
}

func checkTransitions(t *testing.T, loc *time.Location) {
	t.Helper()
	spring := time.Date(2026, 3, 8, 7, 0, 0, 0, time.UTC)
	fall := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)
	before := spring.Add(-time.Second).In(loc)
	after := spring.In(loc)
	if before.Hour() != 1 || after.Hour() != 3 ||
		before.IsDST() || !after.IsDST() {
		t.Fatal(before, after)
	}
	start, end := after.ZoneBounds()
	if !start.Equal(spring) || !end.Equal(fall) {
		t.Fatal(start, end)
	}
	fixed := after.In(time.FixedZone("fixed", -14400))
	start, end = fixed.ZoneBounds()
	if !start.IsZero() || !end.IsZero() || !fixed.Equal(after) {
		t.Fatal(start, end, fixed)
	}
	if fixed.Location().String() != "fixed" || fixed.IsDST() {
		t.Fatal(fixed)
	}
	for _, tc := range []struct {
		month time.Month
		day   int
		want  time.Duration
	}{
		{time.March, 8, 23 * time.Hour},
		{time.November, 1, 25 * time.Hour},
	} {
		v := time.Date(2026, tc.month, tc.day, 0, 0, 0, 0, loc)
		if civilDayLength(v) != tc.want ||
			v.Add(24*time.Hour).Hour() == 0 {
			t.Fatal(v, civilDayLength(v))
		}
	}
}

func TestAmbiguousInput(t *testing.T) {
	loc, err := syntheticLocation()
	if err != nil {
		t.Fatal(err)
	}
	fold := time.Date(2026, 11, 1, 1, 30, 0, 0, loc)
	a := time.Date(2026, 11, 1, 5, 30, 0, 0, time.UTC)
	if !fold.Equal(a) && !fold.Equal(a.Add(time.Hour)) {
		t.Fatal(fold)
	}
	gap := time.Date(2026, 3, 8, 2, 30, 0, 0, loc)
	if gap.Hour() == 2 {
		t.Fatal("nonexistent hour", gap)
	}
}

func TestMalformedData(t *testing.T) {
	if _, err := time.LoadLocationFromTZData("bad", []byte("bad")); err == nil {
		t.Fatal("malformed TZif accepted")
	}
	if loc, err := time.LoadLocation("UTC"); err != nil || loc != time.UTC {
		t.Fatal(loc, err)
	}
}

func TestOutput(t *testing.T) {
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q, want %q", b.Bytes(), want)
	}
}
