package main

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::raw-stream[]
func encode(dst io.Writer, src io.Reader, level int) error {
	w, err := flate.NewWriter(dst, level)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, src); err != nil {
		return err
	}
	return w.Close()
}

func decode(dst io.Writer, src io.Reader) error {
	r := flate.NewReader(src)
	defer r.Close()
	_, err := io.Copy(dst, r)
	return err
}

// end::raw-stream[]

// tag::blocks[]
func run(out io.Writer) error {
	var encoded bytes.Buffer
	src := strings.NewReader("cedar")
	err := encode(&encoded, src, flate.NoCompression)
	if err != nil {
		return err
	}
	for _, c := range []struct{ name, data string }{
		{"from encode", encoded.String()},
		{"by hand", "\x01\x05\x00\xfa\xffcedar"},
		{"other letter", "\x01\x05\x00\xfa\xffCedar"},
		{"wrong length", "\x01\x04\x00\xfa\xffceda"},
		{"cut short", "\x01\x05\x00\xfa\xffceda"},
		{"type 11", "\x07"},
	} {
		var data strings.Builder
		err := decode(&data, strings.NewReader(c.data))
		fmt.Fprintf(out, "%-12s %q, %v\n", c.name, data.String(), err)
	}
	return nil
}

// end::blocks[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
