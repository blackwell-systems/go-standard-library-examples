package main

import (
	"bytes"
	"os"
	"testing"
	"time"
	"uuid"
)

func TestGenerationShape(t *testing.T) {
	for _, tc := range []struct {
		name string
		new  func() uuid.UUID
		want byte
	}{
		{"New (pinned)", uuid.New, 4},
		{"NewV4", uuid.NewV4, 4},
		{"NewV7", uuid.NewV7, 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for range 32 {
				id := tc.new()
				v, variant := shape(id)
				if v != tc.want || variant != 2 {
					t.Fatal(v, variant)
				}
				if got, err := uuid.Parse(id.String()); err != nil || got != id {
					t.Fatal(got, err)
				}
			}
		})
	}
}

func TestFixedTimestamp(t *testing.T) {
	id := uuid.MustParse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	if ms, ok := unixMillis(id); !ok || ms != 1645557742000 {
		t.Fatal(ms, ok)
	}
	for _, id := range []uuid.UUID{uuid.Nil(), uuid.Max(), uuid.NewV4()} {
		if _, ok := unixMillis(id); ok {
			t.Fatal("accepted non-v7 value")
		}
	}
}

func TestSequentialOrderObservation(t *testing.T) {
	// A clock change can invalidate a universal ordering assertion.
	first := time.Now().UnixMilli()
	previous := uuid.NewV7()
	discontinuities := 0
	for range 256 {
		next := uuid.NewV7()
		if previous.Compare(next) >= 0 {
			discontinuities++
		}
		previous = next
	}
	t.Logf("observed non-increases=%d wall start=%d end=%d",
		discontinuities, first, time.Now().UnixMilli())
	// Observational only: no test of uniqueness, clock stability, or
	// order across processes or concurrently returning calls.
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
