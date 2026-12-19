package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == helper {
		if err := child(os.Args[2], os.Stdin, os.Stdout); err != nil {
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

func TestShared(t *testing.T) {
	p := program(t)
	got, err := observe(context.Background(), p, p)
	if err != nil || got != (observation{"first\n", "tail\n", true}) {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestFrontFailure(t *testing.T) {
	_, err := observe(context.Background(), program(t), filepath.Join(t.TempDir(), "absent"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

func TestPreCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p := program(t)
	if _, err := observe(ctx, p, p); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestRecords(t *testing.T) {
	for _, input := range []string{"f", "first\ntai", "first\ntail\nextra"} {
		if _, err := records(strings.NewReader(input), func() error { return nil }); err == nil {
			t.Fatal("accepted incomplete or extra data")
		}
	}
	if _, err := records(strings.NewReader("first\ntail\n"), func() error { return io.ErrClosedPipe }); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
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
