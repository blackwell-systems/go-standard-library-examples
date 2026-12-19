package main

import (
	"bytes"
	"os"
	"testing"
	"time"
)

func TestZeroAndEpoch(t *testing.T) {
	var zero time.Time
	epoch := time.Unix(0, 0).UTC()
	if !zero.IsZero() || epoch.IsZero() || zero.Equal(epoch) {
		t.Fatal(zero, epoch)
	}
	if zero.Year() != 1 || epoch.Year() != 1970 {
		t.Fatal(zero, epoch)
	}
}

func TestNegativeEpoch(t *testing.T) {
	v := time.Unix(0, -1)
	if v.Unix() != -1 || v.Nanosecond() != 999999999 ||
		v.UnixMilli() != -1 || v.UnixMicro() != -1 {
		t.Fatal(v)
	}
}

func TestConstructorsAndUnits(t *testing.T) {
	for _, tc := range []struct {
		name string
		got  time.Time
		ns   int64
	}{
		{"milliseconds", time.UnixMilli(-1), -1000000},
		{"microseconds", time.UnixMicro(-1), -1000},
		{"seconds", time.Unix(-1, 0), -1000000000},
		{"normalization", time.Unix(-1, 1500000000), 500000000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got.UnixNano() != tc.ns {
				t.Fatal(tc.got, tc.ns)
			}
		})
	}
	// All assertions use in-range values; out-of-range results
	// of UnixNano, UnixMicro and UnixMilli are undefined.
}

func TestNormalizedDate(t *testing.T) {
	civil := time.Date(2026, time.February, 30, 0, 0, 0, 0, time.UTC)
	instant := time.Unix(-1, 1500000000)
	if civil != time.Date(2026, time.March, 2, 0, 0, 0, 0, time.UTC) ||
		!instant.Equal(time.Unix(0, 500000000)) {
		t.Fatal(civil, instant)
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
