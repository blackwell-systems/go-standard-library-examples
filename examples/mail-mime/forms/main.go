package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
)

// tag::build-form[]
func buildForm(w *multipart.Writer) error {
	if err := w.WriteField("tag", "oak"); err != nil {
		return err
	}
	if err := w.WriteField("tag", "elm"); err != nil {
		return err
	}
	p, err := w.CreateFormFile("record", "../record.txt")
	if err != nil {
		return err
	}
	if _, err := io.WriteString(p, "record data"); err != nil {
		return err
	}
	return w.Close()
}

// end::build-form[]

// tag::show-form[]
func showForm(w io.Writer, r *multipart.Reader) (err error) {
	form, err := r.ReadForm(0)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, form.RemoveAll()) }()
	fmt.Fprintln(w, "tag:", form.Value["tag"])
	for _, fh := range form.File["record"] {
		if err := showFile(w, fh); err != nil {
			return err
		}
	}
	return nil
}

func showFile(w io.Writer, fh *multipart.FileHeader) error {
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer f.Close()
	part := make([]byte, 4)
	if _, err := f.ReadAt(part, 7); err != nil {
		return err
	}
	fmt.Fprintf(w, "%s size=%d %q\n", fh.Filename, fh.Size, part)
	return nil
}

// end::show-form[]

func run(w io.Writer) error {
	// tag::form-use[]
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	if err := buildForm(mw); err != nil {
		return err
	}
	return showForm(w, multipart.NewReader(&b, mw.Boundary()))
	// end::form-use[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
