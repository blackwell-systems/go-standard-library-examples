package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"
)

// tag::valuers[]
type user struct {
	name     string
	password string
}

func (u user) LogValue() slog.Value {
	return slog.StringValue(u.name)
}

type request struct {
	id string
	by user
}

func (r request) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", r.id), slog.Any("by", r.by))
}

// end::valuers[]

func withoutTime(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

func run(w io.Writer) error {
	// tag::resolve[]
	req := request{"oak", user{"ada", "secret"}}
	v := slog.AnyValue(req)
	resolved := v.Resolve()
	fmt.Fprintln(w, v.Kind(), "resolves to", resolved.Kind())
	for _, a := range resolved.Group() {
		fmt.Fprintln(w, a.Key, a.Value.Kind())
	}
	opts := &slog.HandlerOptions{ReplaceAttr: withoutTime}
	slog.New(slog.NewJSONHandler(w, opts)).Info("got", "req", req)
	// end::resolve[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
