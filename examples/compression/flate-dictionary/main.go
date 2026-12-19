package main

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"os"
)

// tag::dictionary[]
func pack(dst io.Writer, level int, input, dict []byte) error {
	w, err := flate.NewWriterDict(dst, level, dict)
	if err != nil {
		return err
	}
	if _, err := w.Write(input); err != nil {
		return err
	}
	return w.Close()
}

func unpack(src io.Reader, dict []byte) ([]byte, error) {
	r := flate.NewReaderDict(src, dict)
	defer r.Close()
	return io.ReadAll(r)
}

// end::dictionary[]

// tag::dictionary-use[]
func run(out io.Writer) error {
	input := []byte("cedar:count=7\ncedar:count=8\n")
	dict := []byte("cedar:count=")

	var b bytes.Buffer
	for _, level := range []int{6, 9} {
		var plain bytes.Buffer
		b.Reset()
		if err := pack(&plain, level, input, nil); err != nil {
			return err
		}
		if err := pack(&b, level, input, dict); err != nil {
			return err
		}
		fmt.Fprintf(out, "level %d: smaller with dictionary: %t\n",
			level, b.Len() < plain.Len())
	}

	for _, d := range []string{"cedar:count=", "maple:count=", ""} {
		data, err := unpack(bytes.NewReader(b.Bytes()), []byte(d))
		fmt.Fprintf(out, "%q:\n  %q, error type %T\n", d, data, err)
	}
	return nil
}

// end::dictionary-use[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
