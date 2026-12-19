package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"
)

func run(w io.Writer) error {
	// tag::clone-record[]
	r := slog.NewRecord(time.Now(), slog.LevelInfo, "event", 0)
	payload := map[string]string{"state": "before"}
	r.AddAttrs(slog.Any("payload", payload))

	queued := r.Clone()
	queued.AddAttrs(slog.String("queue", "elm"))
	r.AddAttrs(slog.String("origin", "oak"))
	payload["state"] = "after"

	show := func(name string, r slog.Record) {
		fmt.Fprintf(w, "%s (%d):", name, r.NumAttrs())
		r.Attrs(func(a slog.Attr) bool {
			fmt.Fprintf(w, " %v", a)
			return true
		})
		fmt.Fprintln(w)
	}
	show("original", r)
	show("clone", queued)
	// end::clone-record[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
