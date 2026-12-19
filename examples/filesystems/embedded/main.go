package main

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// tag::embed-assets[]

//go:embed assets/message.txt
var message string

//go:embed assets/message.txt
var raw []byte

//go:embed assets
var standard embed.FS

//go:embed all:assets
var complete embed.FS

// end::embed-assets[]

// tag::asset-consumer[]
func load(source fs.FS, name string) (string, error) {
	data, err := fs.ReadFile(source, name)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// end::asset-consumer[]

func run(w io.Writer) error {
	// tag::embed-use[]
	view, err := fs.Sub(standard, "assets")
	if err != nil {
		return err
	}
	text, err := load(view, "message.txt")
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "string=%q bytes=%q file=%q\n", message, raw, text)
	for _, assets := range []embed.FS{standard, complete} {
		names, err := fs.Glob(assets, "assets/*")
		if err != nil {
			return err
		}
		fmt.Fprintln(w, names)
	}
	// end::embed-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
