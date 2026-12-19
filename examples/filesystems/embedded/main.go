package main

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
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
	return string(data), err
}

// end::asset-consumer[]

func run(w io.Writer) error {
	view, err := fs.Sub(standard, "assets")
	if err != nil {
		return err
	}
	data, err := load(view, "message.txt")
	if err != nil {
		return err
	}
	entries, err := fs.ReadDir(view, ".")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "text=%q bytes=%q fs=%q entries=%d\n",
		strings.TrimSpace(message), strings.TrimSpace(string(raw)),
		strings.TrimSpace(data), len(entries))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
