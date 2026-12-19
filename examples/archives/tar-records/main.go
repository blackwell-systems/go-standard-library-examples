package main

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::create[]
func writeEntry(dst io.Writer, body string) error {
	w := tar.NewWriter(dst)
	h := &tar.Header{
		Name: "sample", Mode: 0600, Size: int64(len(body)),
		Format: tar.FormatUSTAR,
	}
	if err := w.WriteHeader(h); err != nil {
		return err
	}
	if _, err := io.WriteString(w, body); err != nil {
		return err
	}
	return w.Close()
}

// end::create[]

// tag::traverse[]
func walk(src io.Reader,
	visit func(*tar.Header, io.Reader) error,
) error {
	r := tar.NewReader(src)
	for {
		h, err := r.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := visit(h, r); err != nil {
			return err
		}
	}
}

// end::traverse[]

func run(out io.Writer) error {
	var b bytes.Buffer
	if err := writeEntry(&b, strings.Repeat("Q", 513)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "archive=%d bytes\n", b.Len()); err != nil {
		return err
	}
	return walk(&b, func(h *tar.Header, r io.Reader) error {
		n, err := io.Copy(io.Discard, r)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "%s: size=%d read=%d\n", h.Name, h.Size, n)
		return err
	})
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
