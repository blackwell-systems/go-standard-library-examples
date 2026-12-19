package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"time"
)

const helper = "book-process-child"

var errWatchdog = errors.New("child watchdog fired")

func child(mode string) int {
	if mode == "wait" {
		time.Sleep(5 * time.Second)
		return 0
	}
	if mode == "fail" {
		return 7
	}
	return 0
}

// tag::start[]
func start(program, mode string) (*os.Process, error) {
	attr := &os.ProcAttr{
		Files: []*os.File{os.Stdin, os.Stdout, os.Stderr},
	}
	return os.StartProcess(program,
		[]string{program, helper, mode}, attr)
}

// end::start[]

// tag::wait[]
func wait(p *os.Process, budget time.Duration) (
	*os.ProcessState, error,
) {
	killed := make(chan error, 1)
	timer := time.AfterFunc(budget, func() {
		killed <- p.Kill()
	})
	state, err := p.Wait()
	if !timer.Stop() {
		// The callback may still be running; join its result.
		err = errors.Join(err, errWatchdog, <-killed)
	}
	return state, err
}

// end::wait[]

// tag::lookup[]
func missing(err error) bool {
	var name user.UnknownUserError
	var uid user.UnknownUserIdError
	var group user.UnknownGroupError
	var gid user.UnknownGroupIdError
	return errors.As(err, &name) || errors.As(err, &uid) ||
		errors.As(err, &group) || errors.As(err, &gid)
}

// end::lookup[]

func run(w io.Writer) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	for _, mode := range []string{"ok", "fail"} {
		p, err := start(program, mode)
		if err != nil {
			return err
		}
		state, err := wait(p, 10*time.Second)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%s exited=%t success=%t code=%d\n",
			mode, state.Exited(), state.Success(), state.ExitCode()); err != nil {
			return err
		}
	}
	// A synthetic lookup error keeps the output independent of the host.
	_, err = fmt.Fprintf(w, "missing=%t other=%t\n",
		missing(user.UnknownUserError("fixture")), missing(os.ErrPermission))
	return err
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == helper {
		os.Exit(child(os.Args[2]))
	}
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
