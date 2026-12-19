package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"errors"
	"fmt"
	"io"
	"os"
)

// privateMethod has no standardized meaning.
const privateMethod uint16 = 65000

// tag::codec[]
func registerWriter(w *zip.Writer) {
	w.RegisterCompressor(privateMethod,
		func(dst io.Writer) (io.WriteCloser, error) {
			return flate.NewWriter(dst, flate.BestSpeed)
		})
}

func registerReader(r *zip.Reader) {
	r.RegisterDecompressor(privateMethod, flate.NewReader)
}

// end::codec[]

func encode(dst io.Writer, method uint16) error {
	w := zip.NewWriter(dst)
	registerWriter(w)
	h := &zip.FileHeader{Name: "report", Method: method}
	h.SetMode(0600)
	entry, err := w.CreateHeader(h)
	if err != nil {
		return err
	}
	_, err = io.WriteString(entry, "oak")
	return errors.Join(err, w.Close())
}

func readEntry(f *zip.File) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(r)
	return body, errors.Join(err, r.Close())
}

func run(out io.Writer) error {
	var b bytes.Buffer
	if err := encode(&b, privateMethod); err != nil {
		return err
	}
	r, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil {
		return err
	}
	f := r.File[0]
	_, err = f.Open()
	fmt.Fprintf(out, "method %d: %v\n", f.Method, err)
	registerReader(r)
	body, err := readEntry(f)
	fmt.Fprintf(out, "after registration: %s err=%v\n", body, err)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
