package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
)

func appendMember(dst io.Writer, name, text string) error {
	w := gzip.NewWriter(dst)
	w.Name = name
	_, err := io.WriteString(w, text)
	return errors.Join(err, w.Close())
}

func pair() ([]byte, error) {
	var b bytes.Buffer
	if err := appendMember(&b, "one", "first"); err != nil {
		return nil, err
	}
	if err := appendMember(&b, "two", "second"); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// tag::member-sequence[]
func readTwo(out io.Writer, src *bufio.Reader) error {
	r, err := gzip.NewReader(src)
	if err != nil {
		return err
	}
	for i := 0; i < 2; i++ {
		if i != 0 {
			if err := r.Reset(src); err != nil {
				return errors.Join(err, r.Close())
			}
		}
		r.Multistream(false)
		data, err := io.ReadAll(r)
		if err != nil {
			return errors.Join(err, r.Close())
		}
		if _, err := fmt.Fprintf(out, "%s=%q\n",
			r.Name, data); err != nil {
			return errors.Join(err, r.Close())
		}
	}
	return r.Close()
}

// end::member-sequence[]

func run(out io.Writer) error {
	b, err := pair()
	if err != nil {
		return err
	}
	src := bufio.NewReader(bytes.NewReader(append(b, "TAIL"...)))
	if err := readTwo(out, src); err != nil {
		return err
	}
	tail, err := io.ReadAll(src)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "suffix=%q\n", tail)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
