package main

import (
	"bytes"
	"os"
	"testing"
	"testing/synctest"
	"time"
)

func TestStopIsNotJoin(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := make(chan struct{})
		release := make(chan struct{})
		timer, done := schedule(time.Second, func() {
			close(started)
			<-release
		})
		<-started
		if timer.C != nil || timer.Stop() {
			t.Error("running callback")
		}
		select {
		case <-done:
			t.Error("callback completed before release")
		default:
		}
		close(release)
		<-done
	})
}

func TestResetCanOverlap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := make(chan struct{})
		release := make(chan struct{})
		done := make(chan struct{})
		timer := time.AfterFunc(time.Second, func() {
			started <- struct{}{}
			<-release
			done <- struct{}{}
		})
		<-started
		if timer.Reset(time.Second) {
			t.Error("running callback reported active timer")
		}
		<-started
		close(release)
		<-done
		<-done
		timer.Stop()
	})
}

func TestStopPendingCallback(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		called := make(chan struct{}, 1)
		timer := time.AfterFunc(time.Second, func() {
			called <- struct{}{}
		})
		if !timer.Stop() {
			t.Fatal("pending callback")
		}
		synctest.Sleep(2 * time.Second)
		select {
		case <-called:
			t.Fatal("stopped callback ran")
		default:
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
