package main

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"os"
)

const payload = "station=cedar\n"

func pack() ([]byte, error) {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	if _, err := io.WriteString(w, payload); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// tag::cut-off[]
func cutOff(src io.Reader, limit int64) ([]byte, error) {
	r, err := zlib.NewReader(src)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(io.LimitReader(r, limit)) // wrong
}

// end::cut-off[]

// tag::verified-zlib[]
func expand(src io.Reader, limit int64) ([]byte, error) {
	if limit < 0 || limit > 1<<20 {
		return nil, errors.New("invalid limit")
	}
	r, err := zlib.NewReader(src)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("expanded data too long")
	}
	return data, nil
}

// end::verified-zlib[]

// tag::bounded-use[]
func run(out io.Writer) error {
	intact, err := pack() // "station=cedar\n", 14 bytes
	if err != nil {
		return err
	}
	damaged := bytes.Clone(intact)
	damaged[len(damaged)-1] ^= 1

	for _, c := range []struct {
		name    string
		encoded []byte
		limit   int64
	}{
		{"intact", intact, 14},
		{"damaged", damaged, 14},
		{"damaged", damaged, 13},
	} {
		a, errA := cutOff(bytes.NewReader(c.encoded), c.limit)
		b, errB := expand(bytes.NewReader(c.encoded), c.limit)
		fmt.Fprintf(out, "%s, limit %d:\n", c.name, c.limit)
		fmt.Fprintf(out, "  cutOff: %q, %v\n", a, errA)
		fmt.Fprintf(out, "  expand: %q, %v\n", b, errB)
	}
	return nil
}

// end::bounded-use[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
