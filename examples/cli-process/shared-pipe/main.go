package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

const helper = "book-shared-pipe-child"

func child(mode string, in io.Reader, out io.Writer) error {
	if mode == "holder" {
		if _, err := io.Copy(io.Discard, in); err != nil {
			return err
		}
		_, err := io.WriteString(out, "tail\n")
		return err
	}
	_, err := io.WriteString(out, "first\n")
	return err
}

func closeFile(p **os.File) error {
	if *p == nil {
		return nil
	}
	f := *p
	*p = nil
	return f.Close()
}

type observation struct {
	first, tail string
	eof         bool
}

// tag::observe[]
func records(r io.Reader, release func() error) (observation, error) {
	var result observation
	first := make([]byte, len("first\n"))
	if _, err := io.ReadFull(r, first); err != nil {
		return result, err
	}
	result.first = string(first)
	if err := release(); err != nil {
		return result, err
	}
	tail := make([]byte, len("tail\n"))
	if _, err := io.ReadFull(r, tail); err != nil {
		return result, err
	}
	result.tail = string(tail)
	var extra [1]byte
	n, err := io.ReadFull(r, extra[:])
	if n != 0 || err != io.EOF {
		return result, errors.Join(err,
			errors.New("expected terminal EOF"))
	}
	result.eof = true
	return result, nil
}

// end::observe[]

func observe(parent context.Context, program, frontProgram string) (result observation, err error) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	r, w, err := os.Pipe()
	if err != nil {
		return result, err
	}
	defer func() { err = errors.Join(err, closeFile(&r), closeFile(&w)) }()
	input, release, err := os.Pipe()
	if err != nil {
		return result, err
	}
	defer func() { err = errors.Join(err, closeFile(&input), closeFile(&release)) }()
	holder := exec.CommandContext(ctx, program, helper, "holder")
	holder.Stdout, holder.Stdin = w, input
	holder.Stderr = os.Stderr
	if err := holder.Start(); err != nil {
		return result, err
	}
	holderJoined := false
	defer func() {
		if !holderJoined {
			cancel()
			err = errors.Join(err, holder.Wait())
		}
	}()
	if err := closeFile(&input); err != nil {
		return result, err
	}
	front := exec.CommandContext(ctx, frontProgram, helper, "front")
	front.Stdout, front.Stderr = w, os.Stderr
	if err := front.Start(); err != nil {
		return result, err
	}
	frontJoined := false
	defer func() {
		if !frontJoined {
			cancel()
			err = errors.Join(err, front.Wait())
		}
	}()
	// tag::join[]
	// The parent no longer owns a writer to the output pipe.
	if err := closeFile(&w); err != nil {
		return result, err
	}
	frontJoined = true
	if err := front.Wait(); err != nil {
		return result, err
	}
	// The holder still owns a writer and awaits release on stdin.
	result, err = records(r, func() error {
		return closeFile(&release)
	})
	if err != nil {
		return result, err
	}
	holderJoined = true
	return result, holder.Wait()
	// end::join[]
}

func run(w io.Writer) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	result, err := observe(context.Background(), program, program)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "first joined: %q\nafter release: %q\nEOF=%t holder joined=true\n", result.first, result.tail, result.eof)
	return err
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
