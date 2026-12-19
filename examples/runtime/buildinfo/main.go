package main

import (
	"debug/buildinfo"
	"fmt"
	"io"
	"os"
	"runtime/debug"
)

// tag::inspect[]
func inspect() (running, file *debug.BuildInfo, err error) {
	running, ok := debug.ReadBuildInfo()
	if !ok {
		return nil, nil, fmt.Errorf("no running build info")
	}
	path, err := os.Executable()
	if err != nil {
		return nil, nil, err
	}
	file, err = buildinfo.ReadFile(path)
	return running, file, err
}

// end::inspect[]

// tag::roundtrip[]
func roundtrip() (*debug.BuildInfo, error) {
	info := &debug.BuildInfo{
		GoVersion: "go1.27.4", Path: "example.com/report",
		Main: debug.Module{
			Path: "example.com/report", Version: "v1.2.3",
		},
		Deps: []*debug.Module{{
			Path: "example.com/dep", Version: "v1.0.0",
			Replace: &debug.Module{
				Path: "example.com/fork", Version: "v1.0.1",
			}}},
		Settings: []debug.BuildSetting{
			{Key: "note", Value: "two words"},
		},
	}
	return debug.ParseBuildInfo(info.String())
}

// end::roundtrip[]

func run(w io.Writer) error {
	running, file, err := inspect()
	if err != nil {
		return err
	}
	if running.GoVersion == "" || running.GoVersion != file.GoVersion {
		return fmt.Errorf("self build version mismatch")
	}
	parsed, err := roundtrip()
	if err != nil {
		return err
	}
	if len(parsed.Deps) != 1 || parsed.Deps[0].Replace == nil || len(parsed.Settings) != 1 {
		return fmt.Errorf("incomplete fixture metadata")
	}
	_, err = fmt.Fprintf(w, "self-version-match=%t\npath=%s replacement=%s\nsetting=%q parsed-go-version=%q\n", running.GoVersion == file.GoVersion, parsed.Path, parsed.Deps[0].Replace.Path, parsed.Settings[0].Value, parsed.GoVersion)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
