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

var errBudget = errors.New("budget expired")

func child(mode string) int {
	switch mode {
	case "fail":
		return 7
	case "stuck":
		time.Sleep(time.Minute)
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
		err = errors.Join(err, errBudget, <-killed)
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
	for _, c := range []struct {
		mode   string
		budget time.Duration
	}{
		{"ok", 30 * time.Second},
		{"fail", 30 * time.Second},
		{"stuck", 100 * time.Millisecond},
	} {
		p, err := start(program, c.mode)
		if err != nil {
			return err
		}
		state, err := wait(p, c.budget)
		if state == nil {
			return err
		}
		fmt.Fprintf(w, "%s: exited=%t code=%d %q err=%v\n",
			c.mode, state.Exited(), state.ExitCode(), state.String(), err)
	}
	// A colon separates the fields of an account record, so it cannot
	// be part of a name.
	_, userErr := user.Lookup("no:user")
	_, groupErr := user.LookupGroup("no:group")
	_, err = fmt.Fprintf(w, "%v, missing=%t\n%v, missing=%t\n",
		userErr, missing(userErr), groupErr, missing(groupErr))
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
