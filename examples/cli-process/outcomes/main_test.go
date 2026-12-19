package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == helper {
		os.Exit(child(os.Stdout, os.Stderr, os.Args[2]))
	}
	os.Exit(m.Run())
}

func newCommand(t *testing.T, mode string) *exec.Cmd {
	t.Helper()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return exec.CommandContext(ctx, program, helper, mode)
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
		t.Fatalf("got %q, want %q", out.Bytes(), want)
	}
}

func TestExit(t *testing.T) {
	cmd := newCommand(t, "fail")
	out, err := cmd.Output()
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("%T %v", err, err)
	}
	if exit.ExitCode() != 7 || string(out) != "record\n" || string(exit.Stderr) != "diagnostic\n" {
		t.Fatalf("out=%q exit=%+v stderr=%q", out, exit, exit.Stderr)
	}
	if cmd.ProcessState == nil || cmd.ProcessState.Success() {
		t.Fatal("unexpected state")
	}
}

func TestExplicitStderr(t *testing.T) {
	cmd := newCommand(t, "fail")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || len(exit.Stderr) != 0 || stderr.String() != "diagnostic\n" || string(out) != "record\n" {
		t.Fatalf("out=%q stderr=%q err=%v", out, stderr.Bytes(), err)
	}
}

func TestLaunchFailure(t *testing.T) {
	cmd := exec.Command(filepath.Join(t.TempDir(), "missing"))
	var out bytes.Buffer
	err := report(&out, cmd)
	var exit *exec.ExitError
	if err == nil || errors.As(err, &exit) || cmd.Process != nil || out.Len() != 0 {
		t.Fatalf("process=%v out=%q err=%v", cmd.Process, out.Bytes(), err)
	}
}

func TestLifecycle(t *testing.T) {
	cmd := newCommand(t, "ok")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err == nil {
		t.Error("second Start succeeded")
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	if cmd.ProcessState == nil || !cmd.ProcessState.Success() {
		t.Fatal("unexpected state")
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("second Wait succeeded")
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestReportWrite(t *testing.T) {
	if err := report(failedWriter{}, newCommand(t, "ok")); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if code := child(failedWriter{}, io.Discard, "ok"); code == 0 {
		t.Fatal("ignored child write failure")
	}
	if code := child(io.Discard, failedWriter{}, "ok"); code == 0 {
		t.Fatal("ignored child diagnostic failure")
	}
}
