package main

import (
	"fmt"
	"io"
	"log"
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
	// tag::bridge-global[]
	log.SetOutput(w)
	log.SetFlags(0)
	slog.Debug("hidden before")
	slog.SetLogLoggerLevel(slog.LevelDebug)
	slog.Debug("visible before")

	slog.SetDefault(slog.New(slog.NewJSONHandler(w,
		&slog.HandlerOptions{
			Level: slog.LevelWarn, ReplaceAttr: withoutTime})))
	log.Print("hidden after")
	slog.SetLogLoggerLevel(slog.LevelWarn)
	log.Print("visible after")
	slog.Error("structured after")
	// end::bridge-global[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
