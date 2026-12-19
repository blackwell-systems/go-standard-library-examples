package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

// tag::limited[]
var errFull = errors.New("no space")

type limited struct {
	bytes.Buffer
	room int
}

func (l *limited) Write(p []byte) (int, error) {
	if len(p) > l.room {
		n, _ := l.Buffer.Write(p[:l.room])
		l.room = 0
		return n, errFull
	}
	l.room -= len(p)
	return l.Buffer.Write(p)
}

// end::limited[]

func run(w io.Writer) error {
	// tag::failure[]
	show := func(call string, err error, out *limited) {
		fmt.Fprintf(w, "%s: %v, output %q\n", call, err, out.String())
	}
	out := &limited{room: 3}
	tw := tabwriter.NewWriter(out, 0, 4, 1, ' ', 0)
	_, err := io.WriteString(tw, "abcdef\n")
	show("Write", err, out)
	out.room = 100
	show("Flush", tw.Flush(), out)

	out = &limited{room: 3}
	tw.Init(out, 0, 4, 1, ' ', 0)
	_, err = io.WriteString(tw, "abcdef\tX\n")
	show("Write", err, out)
	show("Flush", tw.Flush(), out)
	out.room = 100
	show("Flush", tw.Flush(), out)
	// end::failure[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
