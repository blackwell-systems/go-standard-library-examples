package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func run(w io.Writer) error {
	// tag::logical-to-host[]
	for _, name := range []string{
		"assets/icons/logo.svg", "assets/../secret", "/etc/passwd",
	} {
		host, err := filepath.Localize(name)
		if err != nil {
			fmt.Fprintf(w, "%s: %v\n", name, err)
			continue
		}
		rel, err := filepath.Rel("assets", host)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s: %s below assets, local=%t\n",
			name, filepath.ToSlash(rel), filepath.IsLocal(host))
	}
	// end::logical-to-host[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
