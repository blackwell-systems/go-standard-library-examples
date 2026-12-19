package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"time"
)

const helper = "book-retention-child"

// tag::prefix[]
type prefix struct {
	data    []byte
	dropped uint64
}

func (p *prefix) Write(b []byte) (int, error) {
	keep := min(len(b), cap(p.data)-len(p.data))
	drop := uint64(len(b) - keep)
	if drop > math.MaxUint64-p.dropped {
		return 0, errors.New("discard count overflow")
	}
	p.data = append(p.data, b[:keep]...)
	p.dropped += drop
	return len(b), nil
}

// end::prefix[]

func child(out, diag io.Writer) error {
	if _, err := io.WriteString(out, "abcdefgh"); err != nil {
		return err
	}
	_, err := io.WriteString(diag, "notice")
	return err
}

// tag::capture[]
func capture(cmd *exec.Cmd, outCap, diagCap int) (
	*prefix, *prefix, error,
) {
	if outCap < 0 || diagCap < 0 {
		return nil, nil, errors.New("negative retention capacity")
	}
	out := &prefix{data: make([]byte, 0, outCap)}
	diag := &prefix{data: make([]byte, 0, diagCap)}
	cmd.Stdout, cmd.Stderr = out, diag
	err := cmd.Run()
	return out, diag, err
}

// end::capture[]

func run(w io.Writer) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, diag, err := capture(exec.CommandContext(ctx, program, helper), 4, 2)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "stdout=%q dropped=%d\nstderr=%q dropped=%d\n", out.data, out.dropped, diag.data, diag.dropped)
	return err
}

func main() {
	var err error
	if len(os.Args) == 2 && os.Args[1] == helper {
		err = child(os.Stdout, os.Stderr)
	} else {
		err = run(os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
