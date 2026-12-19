package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing/iotest"
	"text/scanner"
)

// tag::collect[]
func collect(src io.Reader) (tokens int, messages []string) {
	var s scanner.Scanner
	s.Init(src)
	s.Error = func(s *scanner.Scanner, msg string) {
		pos := s.Position
		if !pos.IsValid() {
			pos = s.Pos()
		}
		messages = append(messages, fmt.Sprintf("%v: %s", pos, msg))
	}
	for s.Scan() != scanner.EOF {
		tokens++
	}
	return tokens, messages
}

// end::collect[]

// tag::keep-error[]
type source struct {
	io.Reader
	err error
}

func (s *source) Read(p []byte) (int, error) {
	n, err := s.Reader.Read(p)
	if err != nil && err != io.EOF {
		s.err = err
	}
	return n, err
}

// end::keep-error[]

func run(w io.Writer) error {
	for _, text := range []string{
		"name = \"oak\nsize = 4", "a\xffb \uFFFD", "size = 12cm",
	} {
		tokens, messages := collect(strings.NewReader(text))
		fmt.Fprintf(w, "%+q\n  %d %q\n", text, tokens, messages)
	}

	errDisk := errors.New("disk failure")
	src := &source{Reader: io.MultiReader(
		strings.NewReader("size = 4"), iotest.ErrReader(errDisk))}
	tokens, messages := collect(src)
	fmt.Fprintf(w, "failing reader\n  %d %q %t\n",
		tokens, messages, errors.Is(src.err, errDisk))
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
