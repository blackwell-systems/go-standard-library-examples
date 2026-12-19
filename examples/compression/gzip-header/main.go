package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"time"
)

// tag::header[]
func encode(dst io.Writer, name string, mod time.Time) error {
	w := gzip.NewWriter(dst)
	w.Header.Name = name
	w.Comment = "station"
	w.Extra = []byte{1, 2}
	w.ModTime = mod
	if _, err := io.WriteString(w, "cedar"); err != nil {
		return err
	}
	return w.Close()
}

func readHeader(src io.Reader) (gzip.Header, error) {
	r, err := gzip.NewReader(src)
	if err != nil {
		return gzip.Header{}, err
	}
	defer r.Close()
	if _, err := io.Copy(io.Discard, r); err != nil {
		return gzip.Header{}, err
	}
	return r.Header, nil
}

// end::header[]

// tag::header-use[]
func run(out io.Writer) error {
	mod := time.Date(2026, 5, 1, 9, 30, 0, 250e6, time.UTC)
	for _, c := range []struct {
		name string
		mod  time.Time
	}{
		{"café.txt", mod},
		{"old.txt", time.Unix(0, 0)},
		{"łódź.txt", mod},
	} {
		var b bytes.Buffer
		if err := encode(&b, c.name, c.mod); err != nil {
			fmt.Fprintf(out, "%s: %v\n", c.name, err)
			continue
		}
		h, err := readHeader(&b)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s: %s %x %d\n  unset=%t %v\n",
			h.Name, h.Comment, h.Extra, h.OS,
			h.ModTime.IsZero(), h.ModTime.UTC())
	}
	return nil
}

// end::header-use[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
