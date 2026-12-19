package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

const helper = "book-outcome-child"

func child(stdout, stderr io.Writer, mode string) int {
	if _, err := fmt.Fprintln(stdout, "record"); err != nil {
		return 1
	}
	if _, err := fmt.Fprintln(stderr, "diagnostic"); err != nil {
		return 1
	}
	if mode == "fail" {
		return 7
	}
	return 0
}

// tag::outcome[]
func report(w io.Writer, cmd *exec.Cmd) error {
	data, err := cmd.Output()
	var exit *exec.ExitError
	switch {
	case err == nil:
		_, err = fmt.Fprintf(w, "success stdout=%q\n", data)
	case errors.As(err, &exit):
		_, err = fmt.Fprintf(w, "exit=%d stdout=%q stderr=%q\n",
			exit.ExitCode(), data, exit.Stderr)
	default:
		return err
	}
	return err
}

// end::outcome[]

func run(w io.Writer) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, mode := range []string{"ok", "fail"} {
		if err := report(w, exec.CommandContext(ctx, program, helper, mode)); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == helper {
		os.Exit(child(os.Stdout, os.Stderr, os.Args[2]))
	}
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
