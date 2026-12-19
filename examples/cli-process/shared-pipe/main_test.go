package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == helper {
		if err := child(os.Args[2]); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func front(t *testing.T, ctx context.Context) *exec.Cmd {
	t.Helper()
	p, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return exec.CommandContext(ctx, p, helper, "front")
}

func TestReleased(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := front(t, ctx)
	var out bytes.Buffer
	cmd.Stdout = &out
	waitErr, err := collect(cmd, true)
	if waitErr != nil || err != nil || out.String() != "report\n" {
		t.Fatalf("%v %v %q", waitErr, err, out.String())
	}
}

func TestHeld(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := front(t, ctx)
	cmd.Stdout = new(bytes.Buffer)
	cmd.WaitDelay = 200 * time.Millisecond
	waitErr, err := collect(cmd, false)
	if !errors.Is(waitErr, exec.ErrWaitDelay) || err != nil || !cmd.ProcessState.Success() || ctx.Err() != nil {
		t.Fatal(waitErr, err, cmd.ProcessState, ctx.Err())
	}
}

func TestStartFailure(t *testing.T) {
	for _, first := range []bool{false, true} {
		cmd := exec.Command(filepath.Join(t.TempDir(), "absent"))
		if waitErr, err := collect(cmd, first); waitErr != nil || !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(waitErr, err)
		}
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
