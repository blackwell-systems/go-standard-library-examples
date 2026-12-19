package main

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"os"
)

// tag::zlib-dictionary[]
func pack(dst io.Writer, input, dict []byte) error {
	w, err := zlib.NewWriterLevelDict(dst, zlib.BestCompression, dict)
	if err != nil {
		return err
	}
	if _, err := w.Write(input); err != nil {
		return err
	}
	return w.Close()
}

func unpack(src io.Reader, dict []byte) ([]byte, error) {
	r, err := zlib.NewReaderDict(src, dict)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

// end::zlib-dictionary[]

func inputs() (dict, wrong, input []byte) {
	return []byte("cedar:count="), []byte("maple:count="),
		[]byte("cedar:count=7\ncedar:count=8\n")
}

func run(out io.Writer) error {
	dict, wrong, input := inputs()
	var b bytes.Buffer
	if err := pack(&b, input, dict); err != nil {
		return err
	}
	for _, d := range [][]byte{dict, wrong, nil} {
		data, err := unpack(bytes.NewReader(b.Bytes()), d)
		fmt.Fprintf(out, "%q:\n  %q, %v\n", d, data, err)
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
