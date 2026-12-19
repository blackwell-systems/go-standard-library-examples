package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"
)

// tag::without-time[]
// withoutTime drops the built-in time field.
func withoutTime(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

// end::without-time[]

func run(w io.Writer) error {
	// tag::typed-record[]
	opts := &slog.HandlerOptions{ReplaceAttr: withoutTime}
	l := slog.New(slog.NewJSONHandler(w, opts))
	l.LogAttrs(context.Background(), slog.LevelInfo, "stored",
		slog.String("id", "oak"),
		slog.Int("count", 2),
		slog.Duration("elapsed", 3*time.Millisecond))
	args := []any{"id"} // the value is missing
	l.Info("unpaired", args...)
	// end::typed-record[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
