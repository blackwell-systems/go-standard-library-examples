package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
)

// tag::offset[]
func appended(dst *bytes.Buffer) error {
	w := zip.NewWriter(dst)
	w.SetOffset(int64(dst.Len()))
	f, err := w.CreateHeader(&zip.FileHeader{
		Name: "oak", Method: zip.Store,
	})
	if err != nil {
		return err
	}
	if _, err := io.WriteString(f, "leaf"); err != nil {
		return err
	}
	return w.Close()
}

// end::offset[]

func run(out io.Writer) error {
	b := bytes.NewBufferString("prefix")
	if err := appended(b); err != nil {
		return err
	}
	r, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil {
		return err
	}
	pos, err := r.File[0].DataOffset()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "prefix=%s data-offset=%d\n", b.Bytes()[:6], pos)
	return err
}
func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
