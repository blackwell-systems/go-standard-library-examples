package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"
)

// tag::handler-error[]
var errFull = errors.New("destination full")

type fullWriter struct{ calls int }

func (f *fullWriter) Write([]byte) (int, error) {
	f.calls++
	return 0, errFull
}

func compare(w io.Writer) {
	var dst fullWriter
	h := slog.NewJSONHandler(&dst, nil)
	r := slog.NewRecord(time.Now(), slog.LevelInfo, "event", 0)
	err := h.Handle(context.Background(), r)
	fmt.Fprintln(w, "Handle:", err)
	slog.New(h).Info("event") // no error result
	fmt.Fprintln(w, "writes attempted:", dst.calls)
}

// end::handler-error[]

func run(w io.Writer) error {
	compare(w)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
