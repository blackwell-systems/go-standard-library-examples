package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == helper {
		if err := child(os.Stdout, os.Args[2:]); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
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

func TestEnvironment(t *testing.T) {
	t.Setenv("BOOK_SAMPLE_VALUE", "parent")
	t.Setenv("BOOK_SAMPLE_MISSING", "parent-only")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	inherited := exec.CommandContext(ctx, program, helper)
	out, err := inherited.Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `value="parent" present=true`) || !strings.Contains(string(out), "missing present=true") {
		t.Fatalf("inherited: %s", out)
	}
	explicit := command(ctx, program)
	out, err = explicit.Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `value="last" present=true`) || !strings.Contains(string(out), "missing present=false") {
		t.Fatalf("explicit: %s", out)
	}
	empty := exec.CommandContext(ctx, program, helper)
	empty.Env = []string{}
	out, err = empty.Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `value="" present=false`) {
		t.Fatalf("empty: %s", out)
	}
}

func TestDirectory(t *testing.T) {
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := command(ctx, program)
	cmd.Dir = filepath.Join(t.TempDir(), "absent")
	if err := cmd.Start(); err == nil {
		_ = cmd.Wait()
		t.Fatal("started in absent directory")
	}
	if cmd.Process != nil {
		t.Fatal("unexpected process")
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestChildWrite(t *testing.T) {
	if err := child(failedWriter{}, nil); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}
