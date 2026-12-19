package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

const helper = "book-env-child"

// tag::command[]
func command(ctx context.Context, program string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, program, helper, "two words", "*")
	cmd.Env = []string{
		"BOOK_SAMPLE_VALUE=first",
		"BOOK_SAMPLE_VALUE=last",
		"BOOK_SAMPLE_EMPTY=",
	}
	return cmd
}

func child(w io.Writer, args []string) error {
	value, present := os.LookupEnv("BOOK_SAMPLE_VALUE")
	empty, hasEmpty := os.LookupEnv("BOOK_SAMPLE_EMPTY")
	_, hasMissing := os.LookupEnv("BOOK_SAMPLE_MISSING")
	_, err := fmt.Fprintf(w, "args=%q\nvalue=%q present=%t\n"+
		"empty=%q present=%t\nmissing present=%t\n",
		args, value, present, empty, hasEmpty, hasMissing)
	return err
}

// end::command[]

// tag::self[]
func run(w io.Writer) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(),
		10*time.Second)
	defer cancel()
	cmd := command(ctx, program)
	cmd.Stdout = w
	return cmd.Run()
}

func main() {
	var err error
	if len(os.Args) > 1 && os.Args[1] == helper {
		err = child(os.Stdout, os.Args[2:])
	} else {
		err = run(os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// end::self[]
