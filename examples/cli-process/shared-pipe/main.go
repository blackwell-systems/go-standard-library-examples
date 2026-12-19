package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

const helper = "book-shared-pipe-child"

// tag::observe[]
func child(role string) error {
	if role == "holder" {
		_, err := io.Copy(io.Discard, os.Stdin) // Stay until EOF.
		return err
	}
	program, err := os.Executable()
	if err != nil {
		return err
	}
	holder := exec.Command(program, helper, "holder")
	holder.Stdin, holder.Stdout = os.Stdin, os.Stdout
	holder.Stderr = os.Stderr
	if err := holder.Start(); err != nil {
		return err
	}
	_, err = fmt.Println("report")
	return err // Exit and leave the holder running.
}

// end::observe[]

// tag::join[]
func collect(cmd *exec.Cmd, releaseFirst bool) (waitErr, err error) {
	input, release, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	gone, mark, err := os.Pipe()
	if err != nil {
		return nil, errors.Join(err, input.Close(), release.Close())
	}
	cmd.Stdin, cmd.Stderr = input, mark
	startErr := cmd.Start()
	err = errors.Join(startErr, input.Close(), mark.Close())
	if releaseFirst {
		err = errors.Join(err, release.Close())
	}
	if startErr == nil {
		waitErr = cmd.Wait()
	}
	if !releaseFirst {
		err = errors.Join(err, release.Close())
	}
	// EOF here means that the holder has exited too.
	_, copyErr := io.Copy(os.Stderr, gone)
	return waitErr, errors.Join(err, copyErr, gone.Close())
}

// end::join[]

func exercise(w io.Writer, program string, delay time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, helper, "front")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.WaitDelay = delay
	waitErr, err := collect(cmd, delay == 0)
	if err != nil {
		return err
	}
	name := "held"
	if delay == 0 {
		name = "released"
	}
	_, err = fmt.Fprintf(w, "%s: success=%t, Wait: %v\n",
		name, cmd.ProcessState.Success(), waitErr)
	return err
}

func run(w io.Writer) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	if err := exercise(w, program, 500*time.Millisecond); err != nil {
		return err
	}
	return exercise(w, program, 0)
}

func main() {
	var err error
	if len(os.Args) == 3 && os.Args[1] == helper {
		err = child(os.Args[2])
	} else {
		err = run(os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
