package main

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"os"
)

// sparseArchive returns an archive in the old GNU sparse format whose first
// entry has the given logical size. The package cannot write sparse entries,
// so the function changes the header of an ordinary entry.
func sparseArchive(size int64) ([]byte, error) {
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
	copy(p[483:], fmt.Sprintf("%011o\x00", size))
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
func inspect(out io.Writer, archive []byte, limit int64) error {
	r := tar.NewReader(bytes.NewReader(archive))
	h, err := r.Next()
	if err != nil {
		return err
	}
	p, err := io.ReadAll(io.LimitReader(r, limit))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "archive=%d size=%d body=%x\n",
		len(archive), h.Size, p)
	return err
}

// end::logical[]

func run(out io.Writer) error {
	// tag::logical-use[]
	for _, size := range []int64{9, 8589934591} {
		p, err := sparseArchive(size)
		if err != nil {
			return err
		}
		if err := inspect(out, p, 12); err != nil {
			return err
		}
	}
	// end::logical-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
