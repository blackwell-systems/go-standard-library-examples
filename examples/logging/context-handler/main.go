package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync/atomic"
)

// tag::context-wrapper[]
type requestKey struct{}

type observing struct {
	next     slog.Handler
	failures *atomic.Int64
}

func (h observing) Enabled(ctx context.Context, l slog.Level) bool {
	return h.next.Enabled(ctx, l)
}

func (h observing) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := ctx.Value(requestKey{}).(string); ok {
		r = r.Clone()
		r.AddAttrs(slog.String("request_id", id))
	}
	err := h.next.Handle(ctx, r)
	if err != nil {
		h.failures.Add(1)
	}
	return err
}

// end::context-wrapper[]

// tag::context-derive[]
func (h observing) WithAttrs(attrs []slog.Attr) slog.Handler {
	return observing{h.next.WithAttrs(attrs), h.failures}
}

func (h observing) WithGroup(name string) slog.Handler {
	return observing{h.next.WithGroup(name), h.failures}
}

// end::context-derive[]

func withoutTime(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

func run(w io.Writer) error {
	// tag::context-use[]
	opts := &slog.HandlerOptions{ReplaceAttr: withoutTime}
	var failures atomic.Int64
	parent := slog.New(observing{
		slog.NewTextHandler(w, opts), &failures})
	child := parent.With("service", "records").
		WithGroup("job").With("kind", "import")

	ctx, cancel := context.WithCancel(context.WithValue(
		context.Background(), requestKey{}, "oak"))
	cancel()
	child.InfoContext(ctx, "child")
	parent.Info("parent")
	fmt.Fprintln(w, "failures:", failures.Load())
	// end::context-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
