package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

// tag::logical-names[]
func logicalName(name string) (bool, string) {
	return fs.ValidPath(name), path.Clean(name)
}

// end::logical-names[]

// tag::localize[]
func hostName(name string) (string, error) {
	return filepath.Localize(name)
}

// end::localize[]

func run(w io.Writer) error {
	for _, name := range []string{".", "a/b", "a/../b", "/a"} {
		valid, cleaned := logicalName(name)
		if _, err := fmt.Fprintf(w, "%q valid=%t clean=%q\n",
			name, valid, cleaned); err != nil {
			return err
		}
	}
	_, err := hostName("a/../b")
	if _, writeErr := fmt.Fprintf(w, "invalid localization: %t\n",
		err != nil); writeErr != nil {
		return writeErr
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
