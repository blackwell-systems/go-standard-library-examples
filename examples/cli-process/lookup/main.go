package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const helper = "book-lookup-child"

// search runs in a process whose current directory is dir.
func search(w io.Writer, dir string) error {
	// tag::search[]
	for _, c := range []struct{ kind, path, name string }{
		{"relative", ".", "tool"},
		{"relative", ".", "./tool"},
		{"absolute", dir, "tool"},
		{"absolute", dir, "absent"},
	} {
		if err := os.Setenv("PATH", c.path); err != nil {
			return err
		}
		path, err := exec.LookPath(c.name)
		fmt.Fprintf(w, "%s PATH, %s: path=%t dot=%t missing=%t\n",
			c.kind, c.name, path != "", errors.Is(err, exec.ErrDot),
			errors.Is(err, exec.ErrNotFound))
	}
	if err := os.Setenv("PATH", ""); err != nil {
		return err
	}
	cmd := exec.Command("tool")
	cmd.Env = []string{"PATH=" + dir}
	err := cmd.Run()
	fmt.Fprintln(w, "PATH only in Env:", err, err == cmd.Err)
	// end::search[]
	return nil
}

func run(w io.Writer) (err error) {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "lookup")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	// The file is found but never started.
	err = os.WriteFile(filepath.Join(dir, "tool"), []byte("inert\n"), 0o700)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, helper, dir)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, w, os.Stderr
	return cmd.Run()
}

func main() {
	var err error
	if len(os.Args) == 3 && os.Args[1] == helper {
		err = search(os.Stdout, os.Args[2])
	} else {
		err = run(os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
