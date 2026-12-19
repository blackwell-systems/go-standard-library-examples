package main

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

// tag::pax[]
func paxArchive() ([]byte, error) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	h := &tar.Header{Name: "a/β", Mode: 0600, Format: tar.FormatPAX}
	if err := w.WriteHeader(h); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// end::pax[]

func run(out io.Writer) error {
	b, err := paxArchive()
	if err != nil {
		return err
	}
	record := "13 path=a/β\n"
	if !bytes.Contains(b, []byte(record)) {
		return fmt.Errorf("missing PAX record")
	}
	r := tar.NewReader(bytes.NewReader(b))
	h, err := r.Next()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "record bytes=%d runes=%d\nname=%s format=%s\n", len(record), utf8.RuneCountInString(record), h.Name, h.Format)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
