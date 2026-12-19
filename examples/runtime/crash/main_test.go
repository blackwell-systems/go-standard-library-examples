package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"testing"
	"time"
)

const crashMarker = "book-runtime-crash-marker"

func TestMain(m *testing.M) {
	if len(os.Args) == 4 && os.Args[1] == "book-crash-child" {
		f, e := os.Create(os.Args[2])
		if e != nil {
			os.Exit(91)
		}
		if e = debug.SetCrashOutput(f, debug.CrashOptions{}); e != nil {
			os.Exit(92)
		}
		if e = f.Close(); e != nil {
			os.Exit(93)
		}
		if os.Args[3] == "disable" {
			if e = debug.SetCrashOutput(nil, debug.CrashOptions{}); e != nil {
				os.Exit(94)
			}
		}
		debug.SetTraceback("single")
		panic(crashMarker)
	}
	if path := os.Getenv(reportVar); path != "" {
		child(path)
	}
	os.Exit(m.Run())
}
func TestCrash(t *testing.T) {
	p, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []string{"enable", "disable"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "crash.txt")
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, p, "book-crash-child", path, mode)
			cmd.Env = append(os.Environ(), "GOTRACEBACK=single")
			out, e := cmd.CombinedOutput()
			var exit *exec.ExitError
			if ctx.Err() != nil || !errors.As(e, &exit) || !bytes.Contains(out, []byte(crashMarker)) {
				t.Fatalf("%v %s", e, out)
			}
			b, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			if bytes.Contains(b, []byte(crashMarker)) != (mode == "enable") {
				t.Fatal("crash duplication mismatch")
			}
		})
	}
}
