package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"testing/fstest"
)

// tag::classify-path-error[]
func missingPath(err error) (string, bool) {
	var pe *fs.PathError
	if errors.Is(err, fs.ErrNotExist) && errors.As(err, &pe) {
		return pe.Path, true
	}
	return "", false
}

// end::classify-path-error[]

func run(w io.Writer) error {
	// tag::metadata-use[]
	mode := fs.ModeDir | 0o750
	fmt.Fprintf(w, "%v directory=%t regular=%t permissions=%03o\n",
		mode, mode.IsDir(), mode.IsRegular(), mode.Perm())

	source := fstest.MapFS{"a": {Data: []byte("abc"), Mode: 0o640}}
	info, err := fs.Stat(source, "a")
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%s mode=%v size=%d\n",
		info.Name(), info.Mode(), info.Size())

	_, err = fs.Stat(source, "b")
	name, missing := missingPath(err)
	fmt.Fprintf(w, "missing=%t name=%s\n", missing, name)
	// end::metadata-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
