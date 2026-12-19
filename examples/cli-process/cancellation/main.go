package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

const helper = "book-cancel-child"

var errCancel = errors.New("shutdown hook failed")

func child(in io.Reader, out io.Writer) error {
	if _, err := io.WriteString(out, "ready\n"); err != nil {
		return err
	}
	_, err := io.Copy(io.Discard, in)
	return err
}

type readiness struct {
	data  bytes.Buffer
	once  sync.Once
	ready chan struct{}
}

func (r *readiness) Write(p []byte) (int, error) {
	n, err := r.data.Write(p)
	if bytes.Contains(r.data.Bytes(), []byte("ready\n")) {
		r.once.Do(func() { close(r.ready) })
	}
	return n, err
}

type result struct {
	waitErr, contextErr error
	state               *os.ProcessState
}

// tag::cancel[]
func configure(cmd *exec.Cmd, in io.Closer, mode string) {
	cmd.WaitDelay = 3 * time.Second
	cmd.Cancel = func() error {
		if err := in.Close(); err != nil {
			return err
		}
		switch mode {
		case "done":
			return os.ErrProcessDone
		case "error":
			return errCancel
		}
		return nil
	}
	if mode == "noop" {
		cmd.Cancel = func() error { return nil }
		cmd.WaitDelay = 100 * time.Millisecond
	}
}

// end::cancel[]

func exercise(parent context.Context, program, mode string) (result, error) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, helper)
	ready := &readiness{ready: make(chan struct{})}
	cmd.Stdout = ready
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return result{}, err
	}
	configure(cmd, in, mode)
	// tag::lifecycle[]
	if err := cmd.Start(); err != nil {
		return result{contextErr: ctx.Err()}, err
	}
	select {
	case <-ready.ready:
		cancel()
	case <-ctx.Done():
		// The context watchdog also reaches the cancellation hook.
	}
	waitErr := cmd.Wait()
	return result{waitErr, ctx.Err(), cmd.ProcessState}, nil
	// end::lifecycle[]
}

func run(w io.Writer) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	for _, mode := range []string{"close", "noop"} {
		res, err := exercise(context.Background(), program, mode)
		if err != nil {
			return err
		}
		var exit *exec.ExitError
		_, err = fmt.Fprintf(w, "%s success=%t canceled=%t exit-error=%t ctx=%t\n", mode, res.state.Success(), errors.Is(res.waitErr, context.Canceled), errors.As(res.waitErr, &exit), errors.Is(res.contextErr, context.Canceled))
		if err != nil {
			return err
		}
	}
	return nil
}

func main() {
	var err error
	if len(os.Args) == 2 && os.Args[1] == helper {
		err = child(os.Stdin, os.Stdout)
	} else {
		err = run(os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
