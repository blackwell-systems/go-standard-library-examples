package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"
)

func withoutTime(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

func run(w io.Writer) error {
	// tag::legacy-bridge[]
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: slog.LevelWarn, ReplaceAttr: withoutTime})
	low := slog.NewLogLogger(h, slog.LevelInfo)
	high := slog.NewLogLogger(h, slog.LevelWarn)
	low.Print("filtered")
	high.Printf("legacy count=%d", 2)
	// end::legacy-bridge[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
