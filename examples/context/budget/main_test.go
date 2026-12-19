package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDeadlineInheritance(t *testing.T) {
	d := time.Now().Add(time.Hour)
	parent, cancel := context.WithDeadline(context.Background(), d)
	defer cancel()
	later, stop := context.WithTimeout(parent, 2*time.Hour)
	defer stop()
	earlier, stopEarlier := context.WithDeadline(parent, d.Add(-time.Minute))
	defer stopEarlier()
	if got, ok := later.Deadline(); !ok || !got.Equal(d) {
		t.Fatal(got, ok)
	}
	if got, ok := earlier.Deadline(); !ok || !got.Equal(d.Add(-time.Minute)) {
		t.Fatal(got, ok)
	}
	cancel()
	<-later.Done()
	<-earlier.Done()
	if later.Err() != context.Canceled || earlier.Err() != context.Canceled {
		t.Fatal("parent cancellation")
	}
}

func TestExpiredDeadline(t *testing.T) {
	for _, timeout := range []time.Duration{0, -time.Second} {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		<-ctx.Done()
		cancel()
		if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
			t.Fatal(ctx.Err())
		}
	}
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Hour))
	defer cancel()
	<-ctx.Done()
	if ctx.Err() != context.DeadlineExceeded {
		t.Fatal(ctx.Err())
	}
}
