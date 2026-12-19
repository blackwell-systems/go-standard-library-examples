package main

import (
	"fmt"
	"io"
	"os"
	"runtime/debug"
)

// tag::roundtrip[]
func example() *debug.BuildInfo {
	return &debug.BuildInfo{
		GoVersion: "go1.27.4",
		Path:      "example.com/report/cmd/report",
		Main: debug.Module{
			Path: "example.com/report", Version: "v1.2.3",
		},
		Deps: []*debug.Module{{
			Path: "example.com/table", Version: "v1.0.0",
			Sum: "h1:original",
			Replace: &debug.Module{
				Path: "example.com/fork", Version: "v1.0.1",
				Sum: "h1:fork",
			}}},
		Settings: []debug.BuildSetting{
			{Key: "-ldflags", Value: "-s -w"},
			{Key: "vcs.modified", Value: "true"},
		},
	}
}

// end::roundtrip[]

func run(w io.Writer) error {
	// tag::parse[]
	text := example().String()
	fmt.Fprint(w, text)
	parsed, err := debug.ParseBuildInfo(text)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "parsed version=%q\n", parsed.GoVersion)
	dep := parsed.Deps[0]
	fmt.Fprintf(w, "original sum=%q fork sum=%q\n",
		dep.Sum, dep.Replace.Sum)
	// end::parse[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
