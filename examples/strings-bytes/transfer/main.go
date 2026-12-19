package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
)

var errSource = errors.New("source failed")
var errSink = errors.New("sink failed")

type source struct {
	done bool
}

func (s *source) Read(p []byte) (int, error) {
	if s.done {
		return 0, io.EOF
	}
	s.done = true
	return copy(p, "abc"), errSource
}

type sink struct {
	got []byte
}

func (s *sink) Write(p []byte) (int, error) {
	n := min(2, len(p))
	s.got = append(s.got, p[:n]...)
	return n, errSink
}

// tag::input[]
func input(b *bytes.Buffer) (int64, error) {
	return b.ReadFrom(&source{})
}

// end::input[]

// tag::output[]
func output(b *bytes.Buffer, w io.Writer) (int64, error) {
	return b.WriteTo(w)
}

// end::output[]

func run(w io.Writer) error {
	var b bytes.Buffer
	n, err := input(&b)
	if _, e := fmt.Fprintf(w, "read: %d %q failed=%t\n", n,
		b.String(), errors.Is(err, errSource)); e != nil {
		return e
	}
	s := new(sink)
	n, err = output(&b, s)
	_, e := fmt.Fprintf(w, "written: %d %q remaining: %q failed=%t\n",
		n, s.got, b.String(), errors.Is(err, errSink))
	return e
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
