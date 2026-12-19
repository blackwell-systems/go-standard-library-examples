package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
)

var (
	errLimit   = errors.New("record exceeds budget")
	errInvalid = errors.New("invalid record")
	errRefused = errors.New("destination refused")
)

// tag::finish-encoding[]
func encodeRecord(dst io.Writer, record []byte) error {
	outer := bufio.NewWriterSize(dst, 64)
	z := gzip.NewWriter(outer)
	if _, err := z.Write(record); err != nil {
		return err
	}
	if err := z.Close(); err != nil {
		return err
	}
	return outer.Flush()
}

// end::finish-encoding[]

// tag::encoded-budget[]
type limitedStage struct {
	buf       bytes.Buffer
	remaining int
}

func (s *limitedStage) Write(p []byte) (int, error) {
	if len(p) > s.remaining {
		return 0, errLimit
	}
	n, err := s.buf.Write(p)
	s.remaining -= n
	return n, err
}

// end::encoded-budget[]

func upperASCII(record []byte) []byte {
	b := bytes.Clone(record)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	return b
}

// tag::stage-record[]
func stageRecord(record []byte, rawMax, wireMax int) ([]byte, error) {
	if rawMax < 0 || wireMax < 0 || len(record) > rawMax {
		return nil, errLimit
	}
	if len(record) == 0 || bytes.Contains(record, []byte{0}) {
		return nil, errInvalid
	}
	s := &limitedStage{remaining: wireMax}
	if err := encodeRecord(s, upperASCII(record)); err != nil {
		return nil, err
	}
	return s.buf.Bytes(), nil
}

// end::stage-record[]

// tag::short-writer[]
type shortWriter struct {
	kept []byte
	room int
}

func (s *shortWriter) Write(p []byte) (int, error) {
	n := min(len(p), s.room)
	s.kept = append(s.kept, p[:n]...)
	s.room -= n
	if n < len(p) {
		return n, errRefused
	}
	return n, nil
}

// end::short-writer[]

func decode(b []byte) (string, error) {
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	text, err := io.ReadAll(z)
	return string(text), errors.Join(err, z.Close())
}

func run(w io.Writer) error {
	// tag::stage-use[]
	staged, err := stageRecord([]byte("oak"), 3, 128)
	if err != nil {
		return err
	}
	text, err := decode(staged)
	fmt.Fprintf(w, "decoded=%q %v\n", text, err)

	_, err = stageRecord([]byte("oak"), 3, 10)
	fmt.Fprintln(w, "ten encoded bytes allowed:", err)

	dst := &shortWriter{room: 2}
	n, err := dst.Write(staged)
	fmt.Fprintf(w, "published=%d kept=%x %v\n", n, dst.kept, err)
	// end::stage-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
