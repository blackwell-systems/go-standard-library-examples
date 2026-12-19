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
	errTooLong  = errors.New("stream exceeds its limit")
	errTrailing = errors.New("data after the end of the archive")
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

// tag::capped[]
// capped fails with errTooLong when r supplies more than left bytes.
type capped struct {
	r    io.Reader
	left int64
}

func (c *capped) Read(p []byte) (int, error) {
	if c.left < 0 {
		return 0, errTooLong
	}
	if int64(len(p)) > c.left+1 {
		p = p[:c.left+1]
	}
	n, err := c.r.Read(p)
	c.left -= int64(n)
	if c.left < 0 {
		return n - 1, errTooLong
	}
	return n, err
}

// end::capped[]

// tag::finish[]
// finish reads what follows the end of an archive. Only zero bytes may.
func finish(r io.Reader) error {
	buf := make([]byte, 512)
	for {
		n, err := r.Read(buf)
		for _, b := range buf[:n] {
			if b != 0 {
				return errTrailing
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// end::finish[]

// tag::read[]
// report returns the body of the only entry of a compressed archive.
func report(src io.Reader, limit int64) ([]byte, error) {
	g, err := gzip.NewReader(src)
	if err != nil {
		return nil, err
	}
	defer g.Close()
	in := &capped{r: g, left: limit}
	r := tar.NewReader(in)
	if _, err := r.Next(); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if _, err := r.Next(); err == nil {
		return nil, errTrailing // a second entry
	} else if err != io.EOF {
		return nil, err
	}
	return body, finish(in)
}

// end::read[]

// repack compresses an uncompressed archive with extra bytes behind it.
func repack(archive, extra []byte) ([]byte, error) {
	var b bytes.Buffer
	g := gzip.NewWriter(&b)
	if _, err := g.Write(append(archive[:len(archive):len(archive)], extra...)); err != nil {
		return nil, err
	}
	err := g.Close()
	return b.Bytes(), err
}

func run(out io.Writer) error {
	var b bytes.Buffer
	if err := compose(&b, "oak"); err != nil {
		return err
	}
	whole := b.Bytes()
	g, err := gzip.NewReader(bytes.NewReader(whole))
	if err != nil {
		return err
	}
	archive, err := io.ReadAll(g)
	if err != nil {
		return err
	}
	padded, err := repack(archive, make([]byte, 8192))
	if err != nil {
		return err
	}
	extra, err := repack(archive, []byte("more"))
	if err != nil {
		return err
	}
	endless, err := repack(archive, make([]byte, 1<<20))
	if err != nil {
		return err
	}
	damaged := bytes.Clone(whole)
	damaged[len(damaged)-8] ^= 1 // the first byte of the gzip checksum

	for _, c := range []struct {
		name string
		data []byte
	}{
		{"as written", whole},
		{"zero blocks added", padded},
		{"text added", extra},
		{"damaged checksum", damaged},
		{"a megabyte of zeros added", endless},
	} {
		body, err := report(bytes.NewReader(c.data), 16<<10)
		fmt.Fprintf(out, "%s: %q err=%v\n", c.name, body, err)
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
