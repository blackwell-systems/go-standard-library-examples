package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"
)

func withoutTime(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

func run(w io.Writer) error {
	// tag::formats[]
	opts := &slog.HandlerOptions{ReplaceAttr: withoutTime}
	for _, h := range []slog.Handler{
		slog.NewTextHandler(w, opts),
		slog.NewJSONHandler(w, opts),
	} {
		slog.New(h).Info("oak elm",
			slog.Group("job", "n", 2),
			slog.Group("", "ok", true),
			slog.Group("empty"),
			"took", 1500*time.Microsecond)
	}
	// end::formats[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
