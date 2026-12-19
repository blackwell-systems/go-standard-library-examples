package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

const helper = "book-runtime-scheduling-child"

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == helper {
		if err := run(os.Stdout); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestGoldenChild(t *testing.T) {
	p, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, p, helper)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, want) {
		t.Fatalf("got %q want %q", out, want)
	}
}

func TestJoin(t *testing.T) {
	var b bytes.Buffer
	join(&b)
	if got, want := b.String(), "worker events=[\"started\" \"recover=<nil>\"]\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestThreadBalance(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		runtime.Gosched()
	}()
	<-done
}

func TestObservations(t *testing.T) {
	if runtime.NumCPU() < 1 || runtime.NumGoroutine() < 1 || runtime.NumCgoCall() < 0 || runtime.Version() == "" || runtime.GOOS == "" || runtime.GOARCH == "" {
		t.Fatal("invalid runtime observation")
	}
}
