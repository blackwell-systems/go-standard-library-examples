package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
)

var (
	errAllowance     = errors.New("invalid allowance")
	errTrailingLimit = errors.New("trailing data limit")
	errTrailingData  = errors.New("trailing archive data")
)

// tag::compose[]
func compose(dst io.Writer, body string) error {
	g := gzip.NewWriter(dst)
	w := tar.NewWriter(g)
	h := &tar.Header{
		Name: "report", Mode: 0600, Size: int64(len(body)),
	}
	if err := w.WriteHeader(h); err != nil {
		return errors.Join(err, g.Close())
	}
	_, err := io.WriteString(w, body)
	tarErr := w.Close()
	return errors.Join(err, tarErr, g.Close())
}

// end::compose[]

// tag::finish[]
func finish(g *gzip.Reader, allowance int64) error {
	// A bounded diagnostic after TAR iteration has reached EOF.
	if allowance < 0 || allowance == int64(^uint64(0)>>1) {
		return errAllowance
	}
	bounded := io.LimitReader(g, allowance+1)
	n, err := io.Copy(io.Discard, bounded)
	closeErr := g.Close()
	if n > allowance {
		return errors.Join(errTrailingLimit, err, closeErr)
	}
	if n != 0 {
		return errors.Join(errTrailingData, err, closeErr)
	}
	return errors.Join(err, closeErr)
}

// end::finish[]

func run(out io.Writer) error {
	var b bytes.Buffer
	if err := compose(&b, "oak"); err != nil {
		return err
	}
	g, err := gzip.NewReader(&b)
	if err != nil {
		return err
	}
	r := tar.NewReader(g)
	h, err := r.Next()
	if err != nil {
		return errors.Join(err, g.Close())
	}
	p, err := io.ReadAll(r) // only a tiny controlled fixture
	if err != nil {
		return errors.Join(err, g.Close())
	}
	if _, err := r.Next(); err != io.EOF {
		return errors.Join(errors.New("expected TAR EOF"), err, g.Close())
	}
	if err := finish(g, 8); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s=%s\nTAR EOF; gzip completion checked\n", h.Name, p)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
