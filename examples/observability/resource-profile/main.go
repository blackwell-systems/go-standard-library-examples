package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/pprof"
)

// tag::profile-lifetime[]
var sessions = pprof.NewProfile("example.com/records.sessions")

type session struct{ name string }

func open(name string) *session {
	s := &session{name}
	sessions.Add(s, 1) // start the stack at open's caller
	return s
}

func (s *session) Close() { sessions.Remove(s) }

// end::profile-lifetime[]

// tag::profile-artifact[]
// save writes a profile to w only if it can be built completely.
func save(w io.Writer, p *pprof.Profile) error {
	var staged bytes.Buffer
	if err := p.WriteTo(&staged, 0); err != nil {
		return fmt.Errorf("collect %s: %w", p.Name(), err)
	}
	if _, err := w.Write(staged.Bytes()); err != nil {
		return fmt.Errorf("store %s: %w", p.Name(), err)
	}
	return nil
}

// end::profile-artifact[]

type fullWriter struct{}

func (fullWriter) Write([]byte) (int, error) {
	return 0, errors.New("disk full")
}

func run(w io.Writer) error {
	// tag::profile-use[]
	first, second := open("oak"), open("elm")
	fmt.Fprintln(w, "open sessions:", sessions.Count())
	first.Close()
	fmt.Fprintln(w, "open sessions:", sessions.Count())
	fmt.Fprintln(w, save(fullWriter{}, sessions))
	second.Close()
	// end::profile-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
