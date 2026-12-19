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
	_, err := io.WriteString(w, payload)
	if err := errors.Join(err, w.Close()); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// tag::verified-zlib[]
func verified(src io.Reader, limit int64) ([]byte, error) {
	if limit < 0 || limit > 1<<20 {
		return nil, errors.New("invalid expanded limit")
	}
	r, err := zlib.NewReader(src)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err := errors.Join(err, r.Close()); err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("expanded limit exceeded")
	}
	return data, nil
}

// end::verified-zlib[]

func run(out io.Writer) error {
	b, err := pack()
	if err != nil {
		return err
	}
	got, err := verified(bytes.NewReader(b), 64)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "verified=%q\n", got); err != nil {
		return err
	}
	b[len(b)-1] ^= 1
	got, err = verified(bytes.NewReader(b), 64)
	if got != nil || !errors.Is(err, zlib.ErrChecksum) {
		return fmt.Errorf("unexpected checksum result: %v", err)
	}
	_, err = fmt.Fprintln(out, "checksum rejected=true")
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
