package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

const maxBudget = 1 << 20

var (
	errBudget   = errors.New("invalid byte budget")
	errTooLarge = errors.New("byte budget exceeded")
	errTrailing = errors.New("trailing compressed data")
	errDomain   = errors.New("count outside 1..100")
)

type record struct {
	Count int `json:"count"`
}

// tag::bounded-read[]
func boundedRead(src io.Reader, limit int64) ([]byte, error) {
	if limit < 0 || limit > maxBudget {
		return nil, errBudget
	}
	data, err := io.ReadAll(io.LimitReader(src, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errTooLarge
	}
	return data, nil
}

// end::bounded-read[]

// tag::one-member[]
func expandOne(frame []byte, limit int64) ([]byte, error) {
	src := bytes.NewReader(frame)
	r, err := gzip.NewReader(src)
	if err != nil {
		return nil, err
	}
	r.Multistream(false)
	data, err := boundedRead(r, limit)
	if err := errors.Join(err, r.Close()); err != nil {
		return nil, err
	}
	if src.Len() != 0 {
		return nil, errTrailing
	}
	return data, nil
}

// end::one-member[]

// tag::admit[]
func admit(src io.Reader, compressed, expanded int64,
	current *record) error {
	if expanded < 0 || expanded > maxBudget {
		return errBudget
	}
	frame, err := boundedRead(src, compressed)
	if err != nil {
		return fmt.Errorf("compressed input: %w", err)
	}
	data, err := expandOne(frame, expanded)
	if err != nil {
		return fmt.Errorf("expanded input: %w", err)
	}
	var next record
	if err := json.Unmarshal(data, &next); err != nil {
		return err
	}
	if next.Count < 1 || next.Count > 100 {
		return errDomain
	}
	*current = next
	return nil
}

// end::admit[]

func pack(input string) ([]byte, error) {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	_, err := io.WriteString(w, input)
	if err := errors.Join(err, w.Close()); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func run(out io.Writer) error {
	b, err := pack(`{"count":7}`)
	if err != nil {
		return err
	}
	current := record{Count: 3}
	if err := admit(bytes.NewReader(b), int64(len(b)), 11, &current); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "accepted count=%d\n", current.Count); err != nil {
		return err
	}
	b[len(b)-8] ^= 1
	if err := admit(bytes.NewReader(b), int64(len(b)), 11, &current); !errors.Is(err, gzip.ErrChecksum) {
		return fmt.Errorf("expected checksum error: %v", err)
	}
	_, err = fmt.Fprintf(out, "rejected checksum; count=%d\n", current.Count)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
