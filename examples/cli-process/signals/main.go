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

var errShutdown = errors.New("parent requested shutdown")

// tag::shutdown[]
func shutdown(parent context.Context, w io.Writer) error {
	ctx, stop := signal.NotifyContext(parent, os.Interrupt)
	defer stop()
	joined := make(chan struct{})
	go func() {
		defer close(joined)
		<-ctx.Done()
	}()
	<-joined
	stop()
	// Cleanup does not inherit the canceled context.
	cleanup, cancel := context.WithTimeout(context.Background(),
		time.Second)
	defer cancel()
	return summarize(cleanup, ctx, w)
}

// end::shutdown[]

func summarize(cleanup, stopped context.Context, w io.Writer) error {
	if err := cleanup.Err(); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "joined=true canceled=%t parent-cause=%t\n",
		errors.Is(stopped.Err(), context.Canceled),
		errors.Is(context.Cause(stopped), errShutdown))
	return err
}

func parentDemo(w io.Writer) error {
	parent, cancel := context.WithCancelCause(context.Background())
	defer cancel(errShutdown)
	cancel(errShutdown)
	return shutdown(parent, w)
}

func run(w io.Writer) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, helper)
	cmd.Stdout, cmd.Stderr = w, os.Stderr
	return cmd.Run()
}

func main() {
	var err error
	if len(os.Args) == 2 && os.Args[1] == helper {
		err = parentDemo(os.Stdout)
	} else {
		err = run(os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
