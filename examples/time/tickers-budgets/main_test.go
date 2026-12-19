package main

import (
	"bytes"
	"context"
	"os"
	"testing"
	"testing/synctest"
	"time"
)

func TestTickerLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		synctest.Sleep(3500 * time.Millisecond)
		<-ticker.C
		// Pinned observation: no catch-up queue at this instant.
		select {
		case <-ticker.C:
			t.Fatal("unexpected catch-up delivery")
		default:
		}
		ticker.Reset(2 * time.Second)
		start := time.Now()
		<-ticker.C
		if time.Since(start) != 2*time.Second {
			t.Fatal("reset period")
		}
		ticker.Stop()
		synctest.Sleep(4 * time.Second)
		select {
		case <-ticker.C:
			t.Fatal("stopped ticker delivered or closed")
		default:
		}
	})
}

func TestInvalidTicker(t *testing.T) {
	if time.Tick(0) != nil || time.Tick(-time.Second) != nil {
		t.Fatal("nonpositive Tick")
	}
	for _, f := range []func(){
		func() { time.NewTicker(0) },
		func() {
			ticker := time.NewTicker(time.Hour)
			defer ticker.Stop()
			ticker.Reset(0)
		},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			f()
		}()
	}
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

func TestPeriodicCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		calls := 0
		err := periodic(ctx, time.Second, func() {
			calls++
			time.Sleep(2500 * time.Millisecond)
			cancel()
		})
		if err != context.Canceled || calls != 1 {
			t.Fatal(err, calls)
		}
	})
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
