package main

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"os"
)

const message = "cedar:count=7\n"

func send(w io.WriteCloser) error {
	if _, err := io.WriteString(w, message); err != nil {
		return err
	}
	return w.Close()
}

// tag::mutate[]
func encodeAfterChange(raw, wrapped io.Writer) error {
	dict := []byte("cedar:count=")
	fw, err := flate.NewWriterDict(io.Discard, 9, dict)
	if err != nil {
		return err
	}
	zw, err := zlib.NewWriterLevelDict(io.Discard, 9, dict)
	if err != nil {
		return err
	}
	if err := errors.Join(send(fw), send(zw)); err != nil {
		return err
	}

	copy(dict, "maple") // a mistake: the writers are still in use
	fw.Reset(raw)
	zw.Reset(wrapped)
	return errors.Join(send(fw), send(zw))
}

// end::mutate[]

// tag::mutate-use[]
func run(out io.Writer) error {
	var raw, wrapped bytes.Buffer
	if err := encodeAfterChange(&raw, &wrapped); err != nil {
		return err
	}
	cedar, maple := []byte("cedar:count="), []byte("maple:count=")

	data, err := io.ReadAll(flate.NewReaderDict(&raw, cedar))
	fmt.Fprintf(out, "flate, cedar: %q, %v\n", data, err)

	_, err = zlib.NewReaderDict(bytes.NewReader(wrapped.Bytes()), cedar)
	fmt.Fprintf(out, "zlib, cedar: %v\n", err)

	r, err := zlib.NewReaderDict(&wrapped, maple)
	if err != nil {
		return err
	}
	data, err = io.ReadAll(r)
	fmt.Fprintf(out, "zlib, maple: %q, %v\n", data, err)
	return nil
}

// end::mutate-use[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
