package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"slices"
	"strings"
)

// tag::limited[]
var errStopped = errors.New("writer stopped")

// limited accepts the first two bytes of a write.
type limited struct{ accepted []byte }

func (l *limited) Write(p []byte) (int, error) {
	if len(p) > 2 {
		l.accepted = append(l.accepted, p[:2]...)
		return 2, errStopped
	}
	l.accepted = append(l.accepted, p...)
	return len(p), nil
}

// end::limited[]

func run(w io.Writer) error {
	// tag::pending[]
	frame := net.Buffers{[]byte("oak"), []byte("leaf")}
	pending := slices.Clone(frame)

	var first limited
	n, err := pending.WriteTo(&first)
	fmt.Fprintf(w, "%d %v: wrote %q, pending %q\n",
		n, err, first.accepted, pending)

	var second strings.Builder
	n, err = pending.WriteTo(&second)
	fmt.Fprintf(w, "%d %v: wrote %q, pending %q\n",
		n, err, second.String(), pending)
	fmt.Fprintf(w, "frame %q\n", frame)
	// end::pending[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
