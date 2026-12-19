package main

import (
	"bytes"
	"context"
	"os"
	"testing"
	"testing/synctest"
	"time"
)

func TestTimerLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		timer := time.NewTimer(time.Second)
		defer timer.Stop()
		if cap(timer.C) != 0 || !timer.Stop() {
			t.Fatal("active timer")
		}
		synctest.Sleep(2 * time.Second)
		select {
		case <-timer.C:
			t.Fatal("stopped timer delivered or closed")
		default:
		}
		if timer.Reset(time.Second) {
			t.Fatal("stopped timer reported active")
		}
		<-timer.C
		if timer.Stop() || timer.Reset(time.Second) {
			t.Fatal("received timer reported active")
		}
		start := time.Now()
		<-timer.C
		if time.Since(start) != time.Second {
			t.Fatal("reset delay")
		}
	})
}

// The return values after elapsed, unreceived expiry are observations of Go 1.27.4.
// The documented true guarantee requires a running timer and no prior receive.
func TestPinnedUnreceivedExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		timer := time.NewTimer(time.Second)
		defer timer.Stop()
		synctest.Sleep(2 * time.Second)
		if !timer.Stop() {
			t.Fatal("Go 1.27.4 unreceived expiry: Stop returned false")
		}
		select {
		case <-timer.C:
			t.Fatal("stale delivery or closed channel")
		default:
		}
		timer.Reset(time.Second)
		synctest.Sleep(2 * time.Second)
		start := time.Now()
		if !timer.Reset(time.Second) {
			t.Fatal("Go 1.27.4 unreceived expiry: Reset returned false")
		}
		<-timer.C
		if time.Since(start) != time.Second {
			t.Fatal("stale value after Reset")
		}
	})
}

func TestDelay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			time.Sleep(time.Second)
			cancel()
		}()
		start := time.Now()
		if err := delay(ctx, time.Minute); err != context.Canceled ||
			time.Since(start) != time.Second {
			t.Fatal(err)
		}
		start = time.Now()
		if err := delay(context.Background(), -time.Second); err != nil ||
			time.Since(start) != 0 {
			t.Fatal(err)
		}
		time.Sleep(0)
		<-time.After(-time.Second)
		if time.Since(start) != 0 {
			t.Fatal("nonpositive delay")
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
