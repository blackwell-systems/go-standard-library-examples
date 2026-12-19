package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
)

type outputPair struct {
	read, write *os.File
}

func (p outputPair) close() error {
	return errors.Join(p.read.Close(), p.write.Close())
}

type pipeFactory func() (*os.File, *os.File, error)

// tag::acquire[]
func acquire(open pipeFactory) (outputPair, outputPair, error) {
	r, w, err := open()
	if err != nil {
		return outputPair{}, outputPair{}, err
	}
	out := outputPair{r, w}
	r, w, err = open()
	if err != nil {
		return outputPair{}, outputPair{}, errors.Join(err, out.close())
	}
	return out, outputPair{r, w}, nil
}

// end::acquire[]

func drain(dst io.Writer, src *os.File, done chan<- error) {
	_, err := io.Copy(dst, src)
	done <- errors.Join(err, src.Close())
}

// tag::owned[]
func owned(cmd *exec.Cmd, out, diag io.Writer, open pipeFactory) error {
	if cmd.Stdout != nil || cmd.Stderr != nil || cmd.Process != nil {
		return errors.New("need fresh command with unset outputs")
	}
	stdout, stderr, err := acquire(open)
	if err != nil {
		return err
	}
	cmd.Stdout, cmd.Stderr = stdout.write, stderr.write
	if err := cmd.Start(); err != nil {
		return errors.Join(err, stdout.close(), stderr.close())
	}
	// Close our write ends: only the child should hold them now.
	closeErr := errors.Join(stdout.write.Close(), stderr.write.Close())
	if closeErr != nil {
		killErr := cmd.Process.Kill()
		return errors.Join(closeErr, killErr, stdout.read.Close(),
			stderr.read.Close(), cmd.Wait())
	}
	done := make(chan error, 2)
	go drain(out, stdout.read, done)
	go drain(diag, stderr.read, done)
	first, second := <-done, <-done
	return errors.Join(first, second, cmd.Wait())
}

// end::owned[]
