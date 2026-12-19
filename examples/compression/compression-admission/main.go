package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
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
	defer r.Close()
	r.Multistream(false)
	data, err := boundedRead(r, limit)
	if err != nil {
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
	if _, err := io.WriteString(w, input); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// tag::admit-use[]
func run(out io.Writer) error {
	current := record{Count: 3}
	for _, c := range []struct{ name, json string }{
		{"good", `{"count":7}`},
		{"damaged", `{"count":8}`},
		{"out of range", `{"count":101}`},
		{"4 MiB of zeros", strings.Repeat("\x00", 4<<20)},
	} {
		b, err := pack(c.json)
		if err != nil {
			return err
		}
		if c.name == "damaged" {
			b[len(b)-8] ^= 1 // the first byte of the CRC32
		}
		err = admit(bytes.NewReader(b), 64<<10, 1<<10, &current)
		fmt.Fprintf(out, "%s: %v; count is %d\n",
			c.name, err, current.Count)
	}
	return nil
}

// end::admit-use[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
