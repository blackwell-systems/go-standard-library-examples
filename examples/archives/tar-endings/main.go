package main

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::count[]
// count returns the number of body bytes in all entries of an archive.
func count(archive []byte) (total int64, err error) {
	r := tar.NewReader(bytes.NewReader(archive))
	for {
		_, err := r.Next()
		if err == io.EOF {
			return total, nil
		}
		if err != nil {
			return total, err
		}
		n, err := io.Copy(io.Discard, r)
		total += n
		if err != nil {
			return total, err
		}
	}
}

// end::count[]

// sample returns a 2560-byte archive with one body of 513 bytes.
func sample() ([]byte, error) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	h := &tar.Header{Name: "sample", Mode: 0600, Size: 513}
	if err := w.WriteHeader(h); err != nil {
		return nil, err
	}
	if _, err := io.WriteString(w, strings.Repeat("Q", 513)); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func run(out io.Writer) error {
	p, err := sample()
	if err != nil {
		return err
	}
	// tag::count-use[]
	for _, end := range []int{2560, 2048, 1025, 1024, 100, 0} {
		n, err := count(p[:end])
		fmt.Fprintf(out, "first %d bytes: body=%d err=%v\n", end, n, err)
	}
	n, err := count(append(p[:2560:2560], p...))
	fmt.Fprintf(out, "archive twice: body=%d err=%v\n", n, err)
	p[2048] = 1
	n, err = count(p)
	fmt.Fprintf(out, "damaged end: body=%d err=%v\n", n, err)
	// end::count-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
