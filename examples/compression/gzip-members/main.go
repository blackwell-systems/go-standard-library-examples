package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
)

type member struct{ name, text string }

// tag::write-members[]
func writeMembers(dst io.Writer, members ...member) error {
	w := gzip.NewWriter(dst)
	for _, m := range members {
		w.Reset(dst)
		w.Name = m.name
		if _, err := io.WriteString(w, m.text); err != nil {
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
	}
	return nil
}

// end::write-members[]

func pair() ([]byte, error) {
	var b bytes.Buffer
	err := writeMembers(&b, member{"one", "first"}, member{"two", "second"})
	return b.Bytes(), err
}

// tag::default-members[]
func readJoined(out io.Writer, src io.Reader) error {
	r, err := gzip.NewReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	data, err := io.ReadAll(r)
	fmt.Fprintf(out, "%s: %q, %v\n", r.Name, data, err)
	return nil
}

// end::default-members[]

// tag::member-sequence[]
func readTwo(out io.Writer, src *bufio.Reader) error {
	r, err := gzip.NewReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	for i := range 2 {
		if i > 0 {
			if err := r.Reset(src); err != nil {
				return err
			}
		}
		r.Multistream(false)
		data, err := io.ReadAll(r)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s: %q\n", r.Name, data)
	}
	return nil
}

// end::member-sequence[]

// tag::members-use[]
func run(out io.Writer) error {
	b, err := pair()
	if err != nil {
		return err
	}
	if err := readJoined(out, bytes.NewReader(b)); err != nil {
		return err
	}
	b = append(b, "TAIL"...)
	if err := readJoined(out, bytes.NewReader(b)); err != nil {
		return err
	}

	src := bufio.NewReader(bytes.NewReader(b))
	if err := readTwo(out, src); err != nil {
		return err
	}
	tail, err := io.ReadAll(src)
	fmt.Fprintf(out, "left over: %q\n", tail)
	return err
}

// end::members-use[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
