package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// archive returns a ZIP with the given entry names. The body of each entry
// is its position in the list.
func archive(names ...string) (*zip.Reader, error) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for i, name := range names {
		f, err := w.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := fmt.Fprint(f, i); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
}

// tag::view[]
func show(out io.Writer, r *zip.Reader) error {
	for i, f := range r.File {
		fmt.Fprintf(out, "File[%d]: %s\n", i, f.Name)
	}
	return fs.WalkDir(r, ".", func(
		name string, d fs.DirEntry, err error,
	) error {
		if err != nil {
			fmt.Fprintf(out, "%s: %v\n", name, err)
			return nil
		}
		if d.IsDir() {
			fmt.Fprintf(out, "%s/\n", name)
			return nil
		}
		body, err := fs.ReadFile(r, name)
		fmt.Fprintf(out, "%s: %q err=%v\n", name, body, err)
		return nil
	})
}

// end::view[]

func run(out io.Writer) error {
	// tag::view-use[]
	r, err := archive("../../key", "docs/plan", "docs/plan", "readme")
	if err != nil {
		return err
	}
	if err := show(out, r); err != nil {
		return err
	}
	body, err := fs.ReadFile(r, "docs/plan")
	fmt.Fprintf(out, "ReadFile docs/plan: %q err=%v\n", body, err)
	// end::view-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
