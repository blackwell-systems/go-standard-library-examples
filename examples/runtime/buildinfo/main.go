package main

import (
	"debug/buildinfo"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
)

// tag::setting[]
func setting(info *debug.BuildInfo, key string) (string, bool) {
	for _, s := range info.Settings {
		if s.Key == key {
			return s.Value, true
		}
	}
	return "", false
}

// end::setting[]

// tag::inspect[]
func inspect() (running, file *debug.BuildInfo, err error) {
	running, ok := debug.ReadBuildInfo()
	if !ok {
		return nil, nil, errors.New("no build information")
	}
	path, err := os.Executable()
	if err != nil {
		return nil, nil, err
	}
	file, err = buildinfo.ReadFile(path)
	return running, file, err
}

// end::inspect[]

func run(w io.Writer) error {
	running, file, err := inspect()
	if err != nil {
		return err
	}
	// tag::show[]
	goos, ok := setting(file, "GOOS")
	fmt.Fprintln(w, "GOOS recorded:", ok)
	fmt.Fprintln(w, "same as runtime.GOOS:", goos == runtime.GOOS)
	fmt.Fprintln(w, "same Go version:",
		running.GoVersion == file.GoVersion)
	fmt.Fprintln(w, "same main package:", running.Path == file.Path)
	// end::show[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
