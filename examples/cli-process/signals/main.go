package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"time"
)

const helper = "book-signal-child"

// tag::shutdown[]
func serve(parent context.Context, w io.Writer,
	work func(context.Context) error) error {
	ctx, stop := signal.NotifyContext(parent, os.Interrupt)
	defer stop()
	joined := make(chan error, 1)
	go func() { joined <- work(ctx) }()
	workErr := <-joined
	cause := context.Cause(ctx)
	stop() // Another interrupt now ends the program.
	// Cleanup does not inherit the canceled context.
	cleanup, cancel := context.WithTimeout(context.Background(),
		10*time.Second)
	defer cancel()
	return errors.Join(workErr, finish(cleanup, w, cause))
}

// end::shutdown[]

// finish stands for cleanup work that has a time limit of its own.
func finish(ctx context.Context, w io.Writer, cause error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "stopped by: %v\nis context.Canceled: %t\n",
		cause, errors.Is(cause, context.Canceled))
	return err
}

// tag::interrupt[]
func interrupted(ctx context.Context) error {
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		return err
	}
	if err := self.Signal(os.Interrupt); err != nil {
		return err
	}
	<-ctx.Done()
	return nil
}

// end::interrupt[]

func run(w io.Writer) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, helper)
	cmd.Stdout, cmd.Stderr = w, os.Stderr
	return cmd.Run()
}

func main() {
	var err error
	if len(os.Args) == 2 && os.Args[1] == helper {
		err = serve(context.Background(), os.Stdout, interrupted)
	} else {
		err = run(os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
