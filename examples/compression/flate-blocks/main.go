package main

import (
	"bytes"
	"compress/flate"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::raw-stream[]
func encode(dst io.Writer, src io.Reader, level int) error {
	w, err := flate.NewWriter(dst, level)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, src)
	return errors.Join(err, w.Close())
}

func decode(dst io.Writer, src io.Reader) error {
	r := flate.NewReader(src)
	_, err := io.Copy(dst, r)
	return errors.Join(err, r.Close())
}

// end::raw-stream[]

func run(out io.Writer) error {
	var compressed, restored bytes.Buffer
	if err := encode(&compressed, bytes.NewBufferString("cedar"), flate.NoCompression); err != nil {
		return err
	}
	if err := decode(&restored, &compressed); err != nil {
		return err
	}
	_, err := fmt.Fprintf(out, "raw restored=%q\n", restored.String())
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
