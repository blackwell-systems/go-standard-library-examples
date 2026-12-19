package main

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"os"
)

// sparseArchive constructs a tiny old-GNU sparse fixture. It is not a
// general sparse writer: archive/tar has no public sparse-map writer API.
func sparseArchive() ([]byte, error) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for _, e := range []struct{ name, body string }{{"sparse", "ABC"}, {"next", "end"}} {
		h := &tar.Header{Name: e.name, Size: int64(len(e.body)), Mode: 0600, Format: tar.FormatGNU}
		if err := w.WriteHeader(h); err != nil {
			return nil, err
		}
		if _, err := io.WriteString(w, e.body); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	p := b.Bytes()
	p[156] = tar.TypeGNUSparse
	for i, n := range []int{2, 2, 7, 1} {
		copy(p[386+12*i:], fmt.Sprintf("%011o\x00", n))
	}
	copy(p[483:], "00000000011\x00") // logical size: octal 11
	checksum(p[:512])
	return p, nil
}

func checksum(h []byte) {
	copy(h[148:156], "        ")
	sum := 0
	for _, v := range h {
		sum += int(v)
	}
	copy(h[148:156], fmt.Sprintf("%06o\x00 ", sum))
}

// tag::logical[]
func inspect(out io.Writer, archive []byte) error {
	r := tar.NewReader(bytes.NewReader(archive))
	h, err := r.Next()
	if err != nil {
		return err
	}
	// This is a known tiny archive, not an untrusted size policy.
	p, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s logical=%d bytes=%x\n",
		h.Name, h.Size, p)
	return err
}

// end::logical[]

func run(out io.Writer) error {
	p, err := sparseArchive()
	if err != nil {
		return err
	}
	return inspect(out, p)
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
