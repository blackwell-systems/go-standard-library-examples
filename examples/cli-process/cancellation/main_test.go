package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == helper {
		if err := child(os.Stdin, os.Stdout); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func program(t *testing.T) string {
	t.Helper()
	p, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestShutdown(t *testing.T) {
	for _, mode := range []string{"close", "done", "error", "noop"} {
		t.Run(mode, func(t *testing.T) {
			res, err := exercise(context.Background(), program(t), mode)
			if err != nil {
				t.Fatal(err)
			}
			if !errors.Is(res.contextErr, context.Canceled) {
				t.Fatalf("ctx: %v", res.contextErr)
			}
			var exit *exec.ExitError
			switch mode {
			case "close":
				if !res.state.Success() || !errors.Is(res.waitErr, context.Canceled) {
					t.Fatalf("%+v", res)
				}
			case "done":
				if !res.state.Success() || res.waitErr != nil {
					t.Fatalf("%+v", res)
				}
			case "error":
				if !res.state.Success() || !errors.Is(res.waitErr, errCancel) {
					t.Fatalf("%+v", res)
				}
			case "noop":
				if res.state.Success() || !errors.As(res.waitErr, &exit) || errors.Is(res.waitErr, context.Canceled) {
					t.Fatalf("%+v", res)
				}
			}
		})
	}
}

func TestPreCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res, err := exercise(ctx, program(t), "close")
	if !errors.Is(err, context.Canceled) || res.state != nil {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestReadyFragments(t *testing.T) {
	r := &readiness{ready: make(chan struct{})}
	_, _ = r.Write([]byte("rea"))
	select {
	case <-r.ready:
		t.Fatal("early readiness")
	default:
	}
	_, _ = r.Write([]byte("dy\n"))
	select {
	case <-r.ready:
	default:
		t.Fatal("missing readiness")
	}
	_, _ = r.Write([]byte("ready\n"))
}

func TestGolden(t *testing.T) {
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
