package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"time"
)

// tag::helper[]
// infof records its caller's position rather than its own.
func infof(l *slog.Logger, format string, args ...any) {
	ctx := context.Background()
	if !l.Enabled(ctx, slog.LevelInfo) {
		return
	}
	var pcs [1]uintptr
	runtime.Callers(2, pcs[:]) // skip Callers and infof
	r := slog.NewRecord(time.Now(), slog.LevelInfo,
		fmt.Sprintf(format, args...), pcs[0])
	_ = l.Handler().Handle(ctx, r)
}

// end::helper[]

// tag::source[]
func replace(groups []string, a slog.Attr) slog.Attr {
	if len(groups) > 0 {
		return a
	}
	switch a.Key {
	case slog.TimeKey:
		return slog.Attr{}
	case slog.SourceKey:
		if src, ok := a.Value.Any().(*slog.Source); ok {
			i := strings.LastIndexByte(src.Function, '.')
			return slog.String("caller", src.Function[i+1:])
		}
	}
	return a
}

func storeRecord(l *slog.Logger) {
	infof(l, "stored %d records", 2)
}

// end::source[]

func run(w io.Writer) error {
	opts := &slog.HandlerOptions{AddSource: true, ReplaceAttr: replace}
	storeRecord(slog.New(slog.NewTextHandler(w, opts)))
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
