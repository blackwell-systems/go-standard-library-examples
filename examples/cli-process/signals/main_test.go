package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == helper {
		if err := serve(context.Background(), os.Stdout, interrupted); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestGolden(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("a process interrupts itself")
	}
	var out bytes.Buffer
	if err := run(&out); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out.Bytes(), want) {
		t.Fatalf("got %q want %q", out.Bytes(), want)
	}
}

var errShutdown = errors.New("parent requested shutdown")

var childTest = flag.Bool("book-signal-isolated", false, "run isolated signal test")

// Reexecute only this test; signal dispositions belong to the child.
func isolated(t *testing.T) bool {
	t.Helper()
	if *childTest {
		return true
	}
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program,
		"-book-signal-isolated", "-test.run=^"+t.Name()+"$")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return false
}

func await(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("no cancellation")
	}
}

func TestParentCancellation(t *testing.T) {
	if !isolated(t) {
		return
	}
	parent, cancel := context.WithCancelCause(context.Background())
	defer cancel(errShutdown)
	ctx, stop := signal.NotifyContext(parent, os.Interrupt)
	defer stop()
	cancel(errShutdown)
	await(t, ctx.Done())
	if !errors.Is(ctx.Err(), context.Canceled) || !errors.Is(context.Cause(ctx), errShutdown) {
		t.Fatal(ctx.Err(), context.Cause(ctx))
	}
}

func TestStop(t *testing.T) {
	if !isolated(t) {
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	stop()
	stop()
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatal(ctx.Err())
	}
}

func receive(t *testing.T, c <-chan os.Signal) {
	t.Helper()
	select {
	case got := <-c:
		if got != os.Interrupt {
			t.Fatal(got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no signal")
	}
}

func TestSignal(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("self Interrupt runtime scoped to Linux and Darwin")
	}
	if !isolated(t) {
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	first := make(chan os.Signal, 1)
	signal.Notify(first, os.Interrupt)
	defer signal.Stop(first)
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	defer self.Release()
	if err := self.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	receive(t, first)
	await(t, ctx.Done())
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatal(ctx.Err())
	}
	second := make(chan os.Signal, 1)
	signal.Notify(second, os.Interrupt)
	defer signal.Stop(second)
	signal.Stop(first)
	stop()
	if err := self.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	receive(t, second)
	select {
	case <-first:
		t.Fatal("delivery after Stop")
	default:
	}
	signal.Stop(second)
	signal.Ignore(os.Interrupt)
	defer signal.Reset(os.Interrupt)
	if !signal.Ignored(os.Interrupt) {
		t.Fatal("Ignore did not set disposition")
	}
	signal.Notify(second, os.Interrupt)
	if signal.Ignored(os.Interrupt) {
		t.Fatal("Notify did not replace Ignore")
	}
}

type broken struct{}

func (broken) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestFinish(t *testing.T) {
	if err := finish(context.Background(), broken{}, nil); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := finish(ctx, io.Discard, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestServeParent(t *testing.T) {
	if !isolated(t) {
		return
	}
	parent, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	var out bytes.Buffer
	err := serve(parent, &out, func(ctx context.Context) error {
		cancel(errShutdown)
		<-ctx.Done()
		return nil
	})
	if err != nil || out.String() != "stopped by: parent requested shutdown\nis context.Canceled: false\n" {
		t.Fatalf("%v %q", err, out.String())
	}
}

func TestResetKeepsIgnore(t *testing.T) {
	if !isolated(t) {
		return
	}
	signal.Ignore(os.Interrupt)
	signal.Reset(os.Interrupt)
	if !signal.Ignored(os.Interrupt) {
		t.Fatal("Reset restored the default action")
	}
}
