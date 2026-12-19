package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"testing/fstest"
)

// tag::acquire[]
func writeTAR(dst io.Writer, source fs.FS) error {
	w := tar.NewWriter(dst)
	err := w.AddFS(source)
	return errors.Join(err, w.Close())
}

func writeZIP(dst io.Writer, source fs.FS) error {
	w := zip.NewWriter(dst)
	err := w.AddFS(source)
	return errors.Join(err, w.Close())
}

// end::acquire[]

// tag::owned[]
func copyOwned(dst io.Writer, source fs.FS, name string) error {
	f, err := source.Open(name)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, f)
	return errors.Join(err, f.Close())
}

// end::owned[]

func source() fstest.MapFS {
	return fstest.MapFS{"dir": {Mode: fs.ModeDir | 0700}, "dir/report": {Data: []byte("oak"), Mode: 0600}}
}

func listTAR(out io.Writer, r *tar.Reader) error {
	for {
		h, err := r.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		fmt.Fprintln(out, h.FileInfo().Mode(), h.Name)
		if h.Typeflag == tar.TypeSymlink {
			fmt.Fprintln(out, "  target:", h.Linkname)
		}
	}
}

func run(out io.Writer) error {
	// tag::acquire-use[]
	tree := fstest.MapFS{
		"dir/report": {Data: []byte("oak"), Mode: 0600},
		"empty":      {Mode: fs.ModeDir | 0700},
		"latest": {
			Data: []byte("dir/report"), Mode: fs.ModeSymlink | 0777,
		},
	}
	var b bytes.Buffer
	if err := writeTAR(&b, tree); err != nil {
		return err
	}
	if err := listTAR(out, tar.NewReader(&b)); err != nil {
		return err
	}
	fmt.Fprintln(out, "ZIP:", writeZIP(io.Discard, tree))
	// end::acquire-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
