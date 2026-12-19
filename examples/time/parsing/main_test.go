package main

import (
	"bytes"
	"errors"
	"os"
	"testing"
	"time"
)

func TestPinnedRFC3339Boundary(t *testing.T) {
	want := []bool{true, true, true, true, true, false, false}
	for i, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			parse, text := accepted(tc.text)
			if parse != want[i] || text != want[i] {
				t.Fatal(parse, text, want[i])
			}
		})
	}
}

func TestMissingFieldsAndYearPivot(t *testing.T) {
	for _, tc := range []struct {
		text string
		year int
	}{
		{"68", 2068},
		{"69", 1969},
	} {
		got, err := time.Parse("06", tc.text)
		if err != nil || got.Year() != tc.year ||
			got.Month() != time.January || got.Day() != 1 {
			t.Fatal(tc, got, err)
		}
	}
	got, err := time.Parse("15:04", "09:30")
	if err != nil || got.Year() != 0 || got.Month() != time.January ||
		got.Day() != 1 || got.Hour() != 9 || got.Minute() != 30 {
		t.Fatal(got, err)
	}
}

func TestFractionAndWeekday(t *testing.T) {
	got, err := time.Parse("2006-01-02 15:04:05",
		"2026-03-01 12:00:00.1234567899")
	if err != nil || got.Nanosecond() != 123456789 {
		t.Fatal(got, err)
	}
	got, err = time.Parse(time.RFC1123Z, "Mon, 01 Mar 2026 12:00:00 +0000")
	if err != nil || got.Weekday() != time.Sunday {
		t.Fatal(got, err)
	}
}

func TestLocationPolicy(t *testing.T) {
	loc := time.FixedZone("example", 3600)
	utc, err := time.Parse(time.DateTime, "2026-03-01 12:00:00")
	if err != nil {
		t.Fatal(err)
	}
	local, err := time.ParseInLocation(time.DateTime,
		"2026-03-01 12:00:00", loc)
	if err != nil || utc.Sub(local) != time.Hour {
		t.Fatal(utc, local, err)
	}
	got, err := time.ParseInLocation("2006-01-02 15:04 MST",
		"2026-03-01 12:00 XYZ", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	name, offset := got.Zone()
	if name != "XYZ" || offset != 0 {
		t.Fatal(name, offset)
	}
}

func TestParseError(t *testing.T) {
	layout, value, ok := errorFields("not-a-date")
	if !ok || layout != time.DateOnly || value != "not-a-date" {
		t.Fatal(layout, value, ok)
	}
	_, err := time.Parse(time.DateOnly, "2026-02-30")
	var detail *time.ParseError
	if !errors.As(err, &detail) || detail.Message == "" {
		t.Fatal(err)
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
