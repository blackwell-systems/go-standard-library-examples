package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
)

func run(w io.Writer) error {
	// tag::logical-names[]
	for _, name := range []string{".", "a/b", `a\b`, "a/../b", "/a"} {
		fmt.Fprintf(w, "%q valid=%t cleaned=%q\n",
			name, fs.ValidPath(name), path.Clean(name))
	}
	// end::logical-names[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
