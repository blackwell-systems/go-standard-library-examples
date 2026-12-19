package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
)

const reportVar = "CRASH_REPORT"

// tag::configure[]
func addCrashFile(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = debug.SetCrashOutput(f, debug.CrashOptions{})
	if err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// end::configure[]

// tag::child[]
func child(path string) {
	if err := addCrashFile(path); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	panic("connection table is corrupt")
}

// end::child[]

// parent runs program again as a child process that crashes.
func parent(w io.Writer, program, path string) error {
	var stderr bytes.Buffer
	cmd := exec.Command(program)
	cmd.Env = append(os.Environ(),
		reportVar+"="+path, "GOTRACEBACK=single")
	cmd.Stderr = &stderr
	err := cmd.Run()
	exit, ok := errors.AsType[*exec.ExitError](err)
	if !ok {
		return fmt.Errorf("child did not fail as expected: %w", err)
	}
	report, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	first, _, _ := strings.Cut(string(report), "\n")
	fmt.Fprintln(w, "exit code:", exit.ExitCode())
	fmt.Fprintln(w, "file begins:", first)
	fmt.Fprintln(w, "same report on standard error:",
		bytes.Equal(report, stderr.Bytes()))
	return nil
}

func run(w io.Writer) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "crash")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	return parent(w, program, filepath.Join(dir, "report.txt"))
}

func main() {
	if path := os.Getenv(reportVar); path != "" {
		child(path)
	}
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
