package main

import (
	"context"
	"testing"
)

func TestIndependentRegistrations(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// A successful stop guarantees this callback will not start.
	stop := context.AfterFunc(ctx, func() { panic("stopped callback ran") })
	a := make(chan struct{})
	b := make(chan struct{})
	stopA := context.AfterFunc(ctx, func() { close(a) })
	stopB := context.AfterFunc(ctx, func() { close(b) })
	if !stop() || stop() {
		t.Fatal("stop must succeed once")
	}
	cancel()
	<-a
	<-b
	if stopA() || stopB() {
		t.Fatal("callback already ran")
	}
}

func TestStopDoesNotJoin(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(done)
		close(started)
		<-release
	})
	cancel()
	<-started
	if stop() {
		t.Error("running callback stopped")
	}
	select {
	case <-done:
		t.Error("callback completed before release")
	default:
	}
	close(release)
	<-done
}

func TestAlreadyCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	<-ctx.Done()
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { close(done) })
	<-done
	if stop() {
		t.Fatal("callback already completed")
	}
}
