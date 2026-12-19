package main

import (
	"bytes"
	"math"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func remaining(deadline, now time.Time) time.Duration {
	return max(0, deadline.Sub(now))
}

func TestBudget(t *testing.T) {
	start := time.Unix(0, 0)
	deadline := start.Add(time.Second)
	if remaining(deadline, start.Add(350*time.Millisecond)) !=
		650*time.Millisecond ||
		remaining(deadline, deadline) != 0 ||
		remaining(deadline, start.Add(2*time.Second)) != 0 {
		t.Fatal("budget")
	}
}

func TestFakeElapsed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		deadline := start.Add(time.Second)
		synctest.Sleep(350 * time.Millisecond)
		if time.Since(start) != 350*time.Millisecond ||
			time.Until(deadline) != 650*time.Millisecond {
			t.Fatal("elapsed or remaining")
		}
	})
}

func TestSharedBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deadline := time.Now().Add(time.Second)
		synctest.Sleep(400 * time.Millisecond)
		if remaining(deadline, time.Now()) != 600*time.Millisecond {
			t.Fatal("first operation")
		}
		synctest.Sleep(350 * time.Millisecond)
		if remaining(deadline, time.Now()) != 250*time.Millisecond {
			t.Fatal("second operation")
		}
		synctest.Sleep(500 * time.Millisecond)
		if remaining(deadline, time.Now()) != 0 {
			t.Fatal("exhausted budget")
		}
	})
}

func TestMonotonicRepresentation(t *testing.T) {
	// Inspect the documented debug suffix, not clock resolution.
	start := time.Now()
	if !strings.Contains(start.String(), " m=") {
		t.Skip("monotonic reading unavailable")
	}
	next := start.Add(time.Second)
	if !strings.Contains(next.String(), " m=") ||
		next.Sub(start) != time.Second {
		t.Fatal("ordinary Add")
	}
	for _, stripped := range []time.Time{
		start.Round(0), start.Truncate(0), start.AddDate(0, 0, 0),
		start.UTC(), start.Local(), start.In(time.UTC),
	} {
		if strings.Contains(stripped.String(), " m=") {
			t.Fatal("monotonic reading retained")
		}
	}
	wall := start.Round(0)
	if !wall.Equal(start) || next.Sub(wall) != time.Second {
		t.Fatal("wall fallback")
	}
}

func TestSubSaturation(t *testing.T) {
	a := time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
	b := time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
	if b.Sub(a) != math.MaxInt64 || a.Sub(b) != math.MinInt64 {
		t.Fatal("Sub saturation")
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
