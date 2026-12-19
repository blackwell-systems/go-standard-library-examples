package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"
)

// tag::redact[]
// redact hides every token that belongs to a request group.
func redact(groups []string, a slog.Attr) slog.Attr {
	i := slices.Index(groups, "request")
	if i < 0 {
		return a
	}
	if a.Key == "token" || slices.Contains(groups[i:], "token") {
		return slog.String(a.Key, "REDACTED")
	}
	return a
}

// end::redact[]

// tag::account[]
type account struct{ label, secret string }

func (a account) LogValue() slog.Value {
	return slog.GroupValue(slog.String("label", a.label))
}

// end::account[]

func run(w io.Writer) error {
	replace := func(groups []string, a slog.Attr) slog.Attr {
		if len(groups) == 0 && a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return redact(groups, a)
	}
	// tag::group-policy[]
	opts := &slog.HandlerOptions{ReplaceAttr: replace}
	l := slog.New(slog.NewTextHandler(w, opts))
	l.Info("direct",
		slog.Group("request", "id", "oak", "token", "s3cr3t"))
	l.Info("other",
		slog.Group("public", "token", "visitor"),
		"account", account{"elm", "s3cr3t"})
	l.WithGroup("api").WithGroup("request").
		Info("derived", "id", "oak", "token", "s3cr3t")
	// end::group-policy[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
