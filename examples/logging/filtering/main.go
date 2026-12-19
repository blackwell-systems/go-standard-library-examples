package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
)

// tag::counters[]
var computed, resolved int

func compute() string { computed++; return "computed" }

type lazy struct{}

func (lazy) LogValue() slog.Value {
	resolved++
	return slog.StringValue("resolved")
}

// end::counters[]

func withoutTime(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

func run(w io.Writer) error {
	ctx := context.Background()
	// tag::filter-evaluation[]
	var level slog.LevelVar // LevelInfo
	l := slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{
		Level: &level, ReplaceAttr: withoutTime}))
	count := func() {
		fmt.Fprintf(w, "computed %d, resolved %d\n", computed, resolved)
	}

	l.Debug("hidden", "eager", compute(), "lazy", lazy{})
	count()
	if l.Enabled(ctx, slog.LevelDebug) {
		l.Debug("guarded", "eager", compute())
	}
	count()
	level.Set(slog.LevelDebug)
	l.Debug("visible", "lazy", lazy{})
	count()
	// end::filter-evaluation[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
