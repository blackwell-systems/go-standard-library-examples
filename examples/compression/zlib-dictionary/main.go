package main

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::zlib-dictionary[]
func pack(dst io.Writer, input, dict []byte) error {
	w, err := zlib.NewWriterLevelDict(dst,
		zlib.BestCompression, dict)
	if err != nil {
		return err
	}
	_, err = w.Write(input)
	return errors.Join(err, w.Close())
}

func unpack(src io.Reader, dict []byte) ([]byte, error) {
	r, err := zlib.NewReaderDict(src, dict)
	if err != nil {
		return nil, err
	}
	out, err := io.ReadAll(r)
	return out, errors.Join(err, r.Close())
}

// end::zlib-dictionary[]

func inputs() (dict, wrong, input []byte) {
	return bytes.Repeat([]byte("cedar:count="), 30),
		bytes.Repeat([]byte("maple:count="), 30),
		bytes.Repeat([]byte("cedar:count="), 5)
}

func run(out io.Writer) error {
	dict, wrong, input := inputs()
	var b bytes.Buffer
	if err := pack(&b, input, dict); err != nil {
		return err
	}
	good, err := unpack(bytes.NewReader(b.Bytes()), dict)
	if err != nil {
		return err
	}
	if !bytes.Equal(good, input) {
		return errors.New("reconstruction mismatch")
	}
	_, err = unpack(bytes.NewReader(b.Bytes()), wrong)
	if !errors.Is(err, zlib.ErrDictionary) {
		return fmt.Errorf("unexpected dictionary result: %v", err)
	}
	_, err = fmt.Fprintln(out, "matched=true\nwrong dictionary rejected=true")
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
