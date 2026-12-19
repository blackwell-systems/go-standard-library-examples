package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestWorkingDirectory(t *testing.T) {
	const marker = "BOOK_SAMPLE_DIR_CHILD"
	if dir := os.Getenv(marker); dir != "" {
		cwd, err := os.Stat(".")
		if err != nil {
			t.Fatal(err)
		}
		expected, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if !os.SameFile(cwd, expected) {
			t.Fatal("child working directory differs")
		}
		return
	}
	dir := t.TempDir()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, "-test.run=^TestWorkingDirectory$")
	cmd.Dir = dir
	env := cmd.Environ()
	if runtime.GOOS != "windows" && runtime.GOOS != "plan9" {
		found := false
		for _, entry := range env {
			if entry == "PWD="+dir {
				found = true
			}
		}
		if !found {
			t.Fatal("Environ did not reflect Dir in PWD")
		}
	}
	cmd.Env = append(env, marker+"="+dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

func TestExecutableSelection(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "plan9" {
		t.Skip("POSIX executable permission and relative PATH control")
	}
	const marker = "BOOK_SAMPLE_PATH_CHILD"
	const name = "book-fixture-tool"
	if dir := os.Getenv(marker); dir != "" {
		t.Setenv("PATH", ".")
		path, err := exec.LookPath(name)
		if path == "" || !errors.Is(err, exec.ErrDot) {
			t.Fatalf("relative path=%q err=%v", path, err)
		}
		cmd := exec.Command(name)
		cmd.Env = []string{"PATH=" + dir}
		if !errors.Is(cmd.Err, exec.ErrDot) {
			t.Fatalf("command lookup: %v", cmd.Err)
		}
		if path, err := exec.LookPath("./" + name); err != nil || path != "./"+name {
			t.Fatalf("explicit path=%q err=%v", path, err)
		}
		t.Setenv("PATH", dir)
		if path, err := exec.LookPath(name); err != nil || path != filepath.Join(dir, name) {
			t.Fatalf("absolute path=%q err=%v", path, err)
		}
		return
	}
	dir := t.TempDir()
	// An inert executable-permission file is located but never executed.
	if err := os.WriteFile(filepath.Join(dir, name), []byte("not a program\n"), 0700); err != nil {
		t.Fatal(err)
	}
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, "-test.run=^TestExecutableSelection$")
	cmd.Dir = dir
	env := cmd.Environ()
	// Preserve other GODEBUG settings while removing a possible ErrDot override.
	for i, entry := range env {
		if value, ok := strings.CutPrefix(entry, "GODEBUG="); ok {
			var kept []string
			for _, setting := range strings.Split(value, ",") {
				if !strings.HasPrefix(setting, "execerrdot=") {
					kept = append(kept, setting)
				}
			}
			env[i] = "GODEBUG=" + strings.Join(kept, ",")
		}
	}
	cmd.Env = append(env, marker+"="+dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
