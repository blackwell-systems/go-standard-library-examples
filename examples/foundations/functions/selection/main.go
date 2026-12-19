package main

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing/fstest"
)

// tag::select[]
func selectNames(fsys fs.FS, dir string,
	keep func(string) bool) ([]string, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if keep == nil || keep(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

// end::select[]

// tag::example[]
func main() {
	memory := fstest.MapFS{"a.txt": {}, "b.log": {}}
	root := "examples/foundations/functions/selection"
	disk := os.DirFS(root + "/testdata")
	text := func(name string) bool {
		return strings.HasSuffix(name, ".txt")
	}
	for _, source := range []fs.FS{memory, disk} {
		names, err := selectNames(source, ".", text)
		fmt.Println(names, err)
	}
	names, err := selectNames(memory, ".", nil)
	fmt.Println("all:", names, err)
	_, err = selectNames(memory, "missing", text)
	fmt.Println("missing:", err != nil)
}

// end::example[]
