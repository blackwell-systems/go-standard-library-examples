package main

import (
	"fmt"
	"io"
	"mime"
	"os"
)

func run(w io.Writer) error {
	// tag::extension-lookup[]
	if err := mime.AddExtensionType(
		".oak", "application/x-oak-record"); err != nil {
		return err
	}
	if err := mime.AddExtensionType(".elm", "text/x-elm"); err != nil {
		return err
	}
	for _, ext := range []string{".oak", ".OAK", "oak", ".elm"} {
		fmt.Fprintf(w, "%s %q\n", ext, mime.TypeByExtension(ext))
	}
	names, err := mime.ExtensionsByType("application/x-oak-record")
	fmt.Fprintln(w, names, err)
	// end::extension-lookup[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
