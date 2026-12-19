package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
)

func run(w io.Writer) error {
	// tag::level-representation[]
	var level slog.Level
	if err := level.UnmarshalText([]byte("error-8")); err != nil {
		return err
	}
	fmt.Fprintln(w, "error-8 is", level)
	data, err := json.Marshal(slog.LevelInfo + 2)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "level 2 is %s\n", data)
	// end::level-representation[]
	// tag::level-var[]
	var threshold slog.LevelVar
	if err := threshold.UnmarshalText([]byte("warn")); err != nil {
		return err
	}
	err = threshold.UnmarshalText([]byte("loud"))
	fmt.Fprintln(w, err)
	text, err := threshold.AppendText([]byte("minimum="))
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%s\n%s\n", text, &threshold)
	// end::level-var[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
