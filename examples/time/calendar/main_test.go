package main

import (
	"bytes"
	"os"
	"testing"
	"time"
)

func TestMonthPolicy(t *testing.T) {
	for _, tc := range []struct {
		year int
		day  int
	}{
		{2024, 29},
		{2026, 28},
	} {
		in := time.Date(tc.year, 1, 31, 12, 30, 5, 9, time.UTC)
		got := nextMonthClamped(in)
		want := time.Date(tc.year, 2, tc.day, 12, 30, 5, 9, time.UTC)
		if got != want || in.AddDate(0, 1, 0).Month() != time.March {
			t.Fatal(got, want)
		}
	}
	dec := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	if got := nextMonthClamped(dec); got.Year() != 2027 ||
		got.Month() != time.January || got.Day() != 31 {
		t.Fatal(got)
	}
}

func TestCalendarComponents(t *testing.T) {
	v := time.Date(2021, time.January, 1, 12, 30, 5, 9, time.UTC)
	y, m, d := v.Date()
	h, min, s := v.Clock()
	iy, iw := v.ISOWeek()
	if y != 2021 || m != time.January || d != 1 ||
		h != 12 || min != 30 || s != 5 || v.Nanosecond() != 9 ||
		v.Weekday() != time.Friday || v.YearDay() != 1 ||
		iy != 2020 || iw != 53 {
		t.Fatal(v, iy, iw)
	}
	if m.String() != "January" || v.Weekday().String() != "Friday" {
		t.Fatal(m, v.Weekday())
	}
}

func TestAbsoluteRounding(t *testing.T) {
	loc := time.FixedZone("east", 19800)
	v := time.Date(2026, 3, 1, 12, 10, 0, 0, loc)
	if v.Truncate(time.Hour).Format(time.TimeOnly) != "11:30:00" ||
		v.Round(time.Hour).Format(time.TimeOnly) != "12:30:00" ||
		startOfCivilDay(v).Format(time.TimeOnly) != "00:00:00" {
		t.Fatal(v)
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
