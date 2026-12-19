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

func run(out io.Writer) error {
	var b bytes.Buffer
	if err := writeTAR(&b, source()); err != nil {
		return err
	}
	r := tar.NewReader(&b)
	for {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if h.Typeflag == tar.TypeDir {
			continue
		}
		if _, err := fmt.Fprintln(out, "tar", h.Name); err != nil {
			return err
		}
	}
	b.Reset()
	if err := writeZIP(&b, source()); err != nil {
		return err
	}
	z, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil {
		return err
	}
	for _, f := range z.File {
		if f.Mode().IsDir() {
			continue
		}
		if _, err := fmt.Fprintln(out, "zip", f.Name); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
