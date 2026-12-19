package main

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"os"
	"time"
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

// tag::times[]
// stored writes one entry in the given format and reads it back.
func stored(format tar.Format, stamp time.Time) (*tar.Header, error) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	err := w.WriteHeader(&tar.Header{
		Name: "a", Mode: 0600, ModTime: stamp, AccessTime: stamp,
		Format: format,
	})
	if err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return tar.NewReader(&b).Next()
}

// end::times[]

func run(out io.Writer) error {
	// tag::times-use[]
	stamp := time.Date(2026, 1, 2, 3, 4, 5, 700_000_000, time.UTC)
	for _, f := range []tar.Format{
		tar.FormatUnknown, tar.FormatPAX, tar.FormatGNU,
	} {
		h, err := stored(f, stamp)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%v: stored as %v, seconds %s, access time %t\n",
			f, h.Format, h.ModTime.UTC().Format("05.000"),
			!h.AccessTime.IsZero())
	}
	// end::times-use[]

	p, err := paxArchive()
	if err != nil {
		return err
	}
	h, err := tar.NewReader(bytes.NewReader(p)).Next()
	if err != nil {
		return err
	}
	// The first header block describes the extended records behind it.
	record, _, _ := bytes.Cut(p[512:], []byte("\n"))
	record = append(record[:len(record):len(record)], '\n')
	_, err = fmt.Fprintf(out, "%q: %d bytes, %d runes, name %s\n",
		record, len(record), utf8.RuneCount(record), h.Name)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
