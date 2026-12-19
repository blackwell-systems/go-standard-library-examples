package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/trace"
	"time"
)

type fullWriter struct{}

func (fullWriter) Write([]byte) (int, error) {
	return 0, errors.New("disk full")
}

func run(w io.Writer) error {
	// tag::recorder-lifecycle[]
	fr := trace.NewFlightRecorder(trace.FlightRecorderConfig{
		MinAge:   5 * time.Second,
		MaxBytes: 1 << 20,
	})
	if err := fr.Start(); err != nil {
		return err
	}
	defer fr.Stop()
	trace.Log(context.Background(), "state", "slow request")

	n, err := fr.WriteTo(fullWriter{})
	fmt.Fprintf(w, "first: %d bytes, %v\n", n, err)

	var snapshot bytes.Buffer
	n, err = fr.WriteTo(&snapshot)
	fmt.Fprintf(w, "second: complete=%t, %v\n",
		n > 0 && n == int64(snapshot.Len()), err)

	fr.Stop()
	_, err = fr.WriteTo(&snapshot)
	fmt.Fprintln(w, "stopped:", err)
	// end::recorder-lifecycle[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
