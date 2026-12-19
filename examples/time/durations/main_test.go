package main

import (
	"bytes"
	"math"
	"os"
	"testing"
	"time"
)

func TestMilliseconds(t *testing.T) {
	const unit = int64(time.Millisecond)
	for _, n := range []int64{0, -1, 1, math.MaxInt64 / unit,
		math.MinInt64 / unit} {
		got, ok := milliseconds(n)
		if !ok || int64(got) != n*unit {
			t.Fatal(n, got, ok)
		}
	}
	for _, n := range []int64{math.MaxInt64/unit + 1,
		math.MinInt64/unit - 1} {
		if got, ok := milliseconds(n); ok || got != 0 {
			t.Fatal(n, got, ok)
		}
	}
}

func TestDurationParse(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  time.Duration
	}{
		{"0", 0},
		{"-1.5s", -1500 * time.Millisecond},
		{"1h2m3s", time.Hour + 2*time.Minute + 3*time.Second},
		{"1us", time.Microsecond},
		{"1µs", time.Microsecond},
		{"1μs", time.Microsecond},
	} {
		got, err := time.ParseDuration(tc.input)
		if err != nil || got != tc.want {
			t.Fatal(tc.input, got, err)
		}
		back, err := time.ParseDuration(got.String())
		if err != nil || back != got {
			t.Fatal(back, err)
		}
	}
	for _, input := range []string{"1", "1.5", "1 h", "1H", "1h-5m", "1d", "1month", "999999999999h"} {
		if _, err := time.ParseDuration(input); err == nil {
			t.Fatal("accepted", input)
		}
	}
}

func TestDurationArithmetic(t *testing.T) {
	d := -1500 * time.Millisecond
	if d.Truncate(time.Second) != -time.Second ||
		d.Round(time.Second) != -2*time.Second {
		t.Fatal(d)
	}
	if d.Round(0) != d || d.Truncate(-time.Second) != d {
		t.Fatal("nonpositive multiple")
	}
	if time.Duration(math.MaxInt64).Round(2) != math.MaxInt64 ||
		time.Duration(math.MinInt64+1).Round(2) != math.MinInt64 ||
		time.Duration(math.MinInt64).Abs() != math.MaxInt64 {
		t.Fatal("saturation")
	}
	if d.Nanoseconds() != -1500000000 ||
		d.Microseconds() != -1500000 || d.Milliseconds() != -1500 ||
		d.Seconds() != -1.5 || d.Minutes() != -0.025 ||
		time.Hour.Hours() != 1 {
		t.Fatal("unit accessors")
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
