package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

const helper = "book-stream-child"
const blocks = 32
const blockSize = 4096

func child(in io.Reader, out, diagnostic io.Writer) error {
	data, err := io.ReadAll(io.LimitReader(in, 16))
	if err != nil {
		return err
	}
	for i := 0; i < blocks; i++ {
		if _, err := io.WriteString(out, strings.Repeat("o", blockSize)); err != nil {
			return err
		}
		if _, err := io.WriteString(diagnostic, strings.Repeat("e", blockSize)); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(out, ":%s", data)
	return err
}

// tag::managed[]
func managed(cmd *exec.Cmd, in io.Reader, out, diag io.Writer) error {
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, diag
	return cmd.Run()
}

// end::managed[]

// tag::single[]
func single(cmd *exec.Cmd, out io.Writer) error {
	if cmd.Stdout != nil || cmd.Process != nil {
		return errors.New("need fresh command with unset stdout")
	}
	r, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	_, copyErr := io.Copy(out, r)
	closeErr := r.Close()
	return errors.Join(copyErr, closeErr, cmd.Wait())
}

// end::single[]

func run(w io.Writer) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	for _, mode := range []string{"managed", "owned"} {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		cmd := exec.CommandContext(ctx, program, helper)
		var out, diag bytes.Buffer
		in := strings.NewReader("oak")
		if mode == "managed" {
			err = managed(cmd, in, &out, &diag)
		} else {
			cmd.Stdin = in
			err = owned(cmd, &out, &diag, os.Pipe)
		}
		cancel()
		if err != nil {
			return err
		}
		if out.Len() < 4 {
			return errors.New("short child output")
		}
		if _, err := fmt.Fprintf(w, "%s stdout=%d stderr=%d suffix=%q\n", mode, out.Len(), diag.Len(), out.Bytes()[out.Len()-4:]); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	var err error
	if len(os.Args) == 2 && os.Args[1] == helper {
		err = child(os.Stdin, os.Stdout, os.Stderr)
	} else {
		err = run(os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
