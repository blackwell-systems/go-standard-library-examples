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

// tag::failing[]
type failing struct{ err error }

func (f failing) Write([]byte) (int, error) { return 0, f.err }

// end::failing[]

func run(w io.Writer) error {
	// tag::multi-dispatch[]
	errDisk := errors.New("disk full")
	errNet := errors.New("collector unreachable")
	h := slog.NewMultiHandler(
		slog.NewTextHandler(failing{errDisk}, nil),
		slog.NewJSONHandler(failing{errNet}, nil),
		slog.NewTextHandler(w, &slog.HandlerOptions{
			Level: slog.LevelError}))

	ctx := context.Background()
	fmt.Fprintln(w, "enabled:", h.Enabled(ctx, slog.LevelInfo))
	r := slog.NewRecord(time.Now(), slog.LevelInfo, "event", 0)
	err := h.Handle(ctx, r)
	fmt.Fprintln(w, "disk:", errors.Is(err, errDisk))
	fmt.Fprintln(w, "collector:", errors.Is(err, errNet))
	// end::multi-dispatch[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
