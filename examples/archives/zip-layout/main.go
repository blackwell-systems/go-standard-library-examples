package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
)

// tag::stored[]
func stored(dst io.Writer, body []byte) error {
	w := zip.NewWriter(dst)
	h := &zip.FileHeader{
		Name: "a", Method: zip.Store,
		CRC32:              crc32.ChecksumIEEE(body),
		CompressedSize64:   uint64(len(body)),
		UncompressedSize64: uint64(len(body)),
	}
	entry, err := w.CreateRaw(h)
	if err != nil {
		return err
	}
	if _, err := entry.Write(body); err != nil {
		return err
	}
	return w.Close()
}

// end::stored[]

// tag::read[]
func readEntry(f *zip.File) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	p, readErr := io.ReadAll(r)
	return p, errors.Join(readErr, r.Close())
}

// end::read[]

func run(out io.Writer) error {
	var b bytes.Buffer
	if err := stored(&b, []byte("abc")); err != nil {
		return err
	}
	r, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil {
		return err
	}
	offset, err := r.File[0].DataOffset()
	if err != nil {
		return err
	}
	p, err := readEntry(r.File[0])
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "archive=%d bytes data=%d\n%s: %s\n", b.Len(), offset, r.File[0].Name, p)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
