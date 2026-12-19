package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == helper {
		if os.Args[2] == "silent" {
			os.Exit(5)
		}
		if err := child(os.Args[2], os.Stdin, os.Stdout); err != nil {
			os.Exit(1)
		}
		if os.Args[2] == "fail" {
			os.Exit(3)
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

var errCancel = errors.New("shutdown hook failed")

// TestHookResults covers the combinations of hook result and child exit.
func TestHookResults(t *testing.T) {
	for _, tc := range []struct {
		name, mode string
		hook       error
		success    bool
		want       error // nil means no error; errExit means *exec.ExitError
	}{
		{"nil", "cooperative", nil, true, context.Canceled},
		{"error", "cooperative", errCancel, true, errCancel},
		{"done", "cooperative", os.ErrProcessDone, true, nil},
		{"nil and nonzero", "fail", nil, false, errExit},
		{"error and nonzero", "fail", errCancel, false, errExit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			cmd, err := command(ctx, program(t), tc.mode, 20*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			closeInput := cmd.Cancel
			cmd.Cancel = func() error {
				if err := closeInput(); err != nil {
					return err
				}
				return tc.hook
			}
			err = stopWhenReady(cmd, cancel)
			if cmd.ProcessState == nil || cmd.ProcessState.Success() != tc.success {
				t.Fatal(cmd.ProcessState, err)
			}
			if tc.want == errExit {
				var exit *exec.ExitError
				if !errors.As(err, &exit) {
					t.Fatal(err)
				}
			} else if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
		})
	}
}

var errExit = errors.New("any exit error")

func TestNilCancel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd, err := command(ctx, program(t), "stubborn", 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	cmd.Cancel = nil
	err = stopWhenReady(cmd, cancel)
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatal(err)
	}
}

func TestExitBeforeReady(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd, err := command(ctx, program(t), "silent", 20*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	err = stopWhenReady(cmd, cancel)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 5 || ctx.Err() != nil {
		t.Fatal(err, ctx.Err())
	}
}

func TestPreCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cmd, err := command(ctx, program(t), "cooperative", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	called := false
	cmd.Cancel = func() error { called = true; return nil }
	err = stopWhenReady(cmd, cancel)
	if !errors.Is(err, context.Canceled) || called || cmd.Process != nil || cmd.ProcessState != nil {
		t.Fatal(err, called, cmd.Process, cmd.ProcessState)
	}
}

func TestReadyFragments(t *testing.T) {
	r := &readiness{ready: make(chan struct{})}
	if _, err := io.WriteString(r, "rea"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-r.ready:
		t.Fatal("early readiness")
	default:
	}
	for _, s := range []string{"dy\nmore", "ready\n"} {
		if n, err := io.WriteString(r, s); n != len(s) || err != nil {
			t.Fatal(n, err)
		}
	}
	select {
	case <-r.ready:
	default:
		t.Fatal("missing readiness")
	}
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
