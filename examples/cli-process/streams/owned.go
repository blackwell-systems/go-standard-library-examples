package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
)

// tag::acquire[]
type outputPair struct {
	read, write *os.File
}

func (p outputPair) close() error {
	return errors.Join(p.read.Close(), p.write.Close())
}

type pipeFactory func() (*os.File, *os.File, error)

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

// tag::owned[]
func drain(dst io.Writer, src *os.File, done chan<- error) {
	_, err := io.Copy(dst, src)
	done <- errors.Join(err, src.Close())
}

func owned(cmd *exec.Cmd, out, diag io.Writer, open pipeFactory) error {
	stdout, stderr, err := acquire(open)
	if err != nil {
		return err
	}
	cmd.Stdout, cmd.Stderr = stdout.write, stderr.write
	if err := cmd.Start(); err != nil {
		return errors.Join(err, stdout.close(), stderr.close())
	}
	// Only the child should hold the write ends now.
	closeErr := errors.Join(stdout.write.Close(), stderr.write.Close())
	done := make(chan error, 2)
	go drain(out, stdout.read, done)
	go drain(diag, stderr.read, done)
	first, second := <-done, <-done
	return errors.Join(closeErr, first, second, cmd.Wait())
}

// end::owned[]
