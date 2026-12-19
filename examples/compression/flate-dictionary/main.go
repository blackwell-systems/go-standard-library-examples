package main

import (
	"bytes"
	"compress/flate"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::dictionary[]
func pack(dst io.Writer, input, dict []byte) error {
	w, err := flate.NewWriterDict(dst,
		flate.BestCompression, dict)
	if err != nil {
		return err
	}
	_, err = w.Write(input)
	return errors.Join(err, w.Close())
}

func unpack(src io.Reader, dict []byte) ([]byte, error) {
	r := flate.NewReaderDict(src, dict)
	out, err := io.ReadAll(r)
	return out, errors.Join(err, r.Close())
}

// end::dictionary[]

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
	bad, err := unpack(bytes.NewReader(b.Bytes()), wrong)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "matched=%t\nwrong dictionary equal=%t\n",
		bytes.Equal(good, input), bytes.Equal(bad, input))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
