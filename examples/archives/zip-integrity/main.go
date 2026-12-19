package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
)

var errTooLarge = errors.New("entry exceeds its limit")

// tag::read[]
func readEntry(f *zip.File, limit int64) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	p, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err == nil && int64(len(p)) > limit {
		err = errTooLarge
	}
	return p, errors.Join(err, r.Close())
}

// end::read[]

// copyRaw returns a new archive with the encoded bytes of one entry.
func copyRaw(f *zip.File) (*zip.Reader, error) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	if err := w.Copy(f); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
}

// damaged returns an archive whose only entry was stored as "oak" before
// its first byte changed.
func damaged() (*zip.Reader, error) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, err := w.CreateHeader(&zip.FileHeader{Name: "report", Method: zip.Store})
	if err != nil {
		return nil, err
	}
	if _, err := io.WriteString(f, "oak"); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	p := b.Bytes()
	r, err := zip.NewReader(bytes.NewReader(p), int64(len(p)))
	if err != nil {
		return nil, err
	}
	off, err := r.File[0].DataOffset()
	if err != nil {
		return nil, err
	}
	p[off] = 'y'
	return r, nil
}

func run(out io.Writer) error {
	// tag::read-use[]
	r, err := damaged()
	if err != nil {
		return err
	}
	rc, err := r.File[0].Open()
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "close without reading:", rc.Close())

	p, err := readEntry(r.File[0], 8)
	fmt.Fprintf(out, "read to the end: %q err=%v\n", p, err)

	c, err := copyRaw(r.File[0])
	fmt.Fprintln(out, "raw copy:", err)
	if err != nil {
		return err
	}
	p, err = readEntry(c.File[0], 8)
	fmt.Fprintf(out, "read the copy: %q err=%v\n", p, err)
	// end::read-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
