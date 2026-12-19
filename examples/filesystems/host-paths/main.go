package main

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
)

// tag::logical-to-host[]
func localAsset(name string) (string, error) {
	return filepath.Localize(name)
}

// end::logical-to-host[]

func run(w io.Writer) error {
	logical := path.Join("assets", "icons", "logo.svg")
	host, err := localAsset(logical)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(filepath.FromSlash("assets"), host)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "logical=%s base=%s extension=%s\n",
		logical, path.Base(logical), path.Ext(logical))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "relative=%s local=%t\n",
		filepath.ToSlash(rel), filepath.IsLocal(host))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
