package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

const helper = "book-cancel-child"

// tag::cancel[]
func child(mode string, in io.Reader, out io.Writer) error {
	if _, err := io.WriteString(out, "ready\n"); err != nil {
		return err
	}
	_, err := io.Copy(io.Discard, in)
	if mode == "stubborn" {
		time.Sleep(time.Minute)
	}
	return err
}

func command(ctx context.Context, program, mode string,
	delay time.Duration) (*exec.Cmd, error) {
	cmd := exec.CommandContext(ctx, program, helper, mode)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	cmd.Cancel = in.Close // Ask: the child reads EOF.
	cmd.WaitDelay = delay // Insist: kill it after this time.
	return cmd, nil
}

// end::cancel[]

// readiness closes ready when the line "ready" has arrived.
type readiness struct {
	seen  []byte
	ready chan struct{}
}

func (r *readiness) Write(p []byte) (int, error) {
	const want = "ready\n"
	if missing := len(want) - len(r.seen); missing > 0 {
		r.seen = append(r.seen, p[:min(len(p), missing)]...)
		if string(r.seen) == want {
			close(r.ready)
		}
	}
	return len(p), nil
}

// tag::lifecycle[]
func stopWhenReady(cmd *exec.Cmd, cancel context.CancelFunc) error {
	out := &readiness{ready: make(chan struct{})}
	cmd.Stdout = out
	if err := cmd.Start(); err != nil {
		return err
	}
	finished := make(chan error, 1)
	go func() { finished <- cmd.Wait() }()
	select {
	case <-out.ready:
		cancel()
		return <-finished
	case err := <-finished:
		return err // The child ended before it was ready.
	}
}

// end::lifecycle[]

func exercise(w io.Writer, program, mode string, delay time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd, err := command(ctx, program, mode, delay)
	if err != nil {
		return err
	}
	waitErr := stopWhenReady(cmd, cancel)
	if cmd.ProcessState == nil {
		return waitErr
	}
	_, err = fmt.Fprintf(w, "%s: success=%t Wait=%q ctx=%q\n",
		mode, cmd.ProcessState.Success(), fmt.Sprint(waitErr), ctx.Err().Error())
	return err
}

func run(w io.Writer) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	if err := exercise(w, program, "cooperative", 20*time.Second); err != nil {
		return err
	}
	return exercise(w, program, "stubborn", 100*time.Millisecond)
}

func main() {
	var err error
	if len(os.Args) == 3 && os.Args[1] == helper {
		err = child(os.Args[2], os.Stdin, os.Stdout)
	} else {
		err = run(os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
