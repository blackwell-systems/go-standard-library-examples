package main

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/textproto"
	"os"
)

// tag::write-parts[]
func writeParts(w *multipart.Writer) error {
	p, err := w.CreatePart(textproto.MIMEHeader{
		"Content-Transfer-Encoding": {"quoted-printable"},
	})
	if err != nil {
		return err
	}
	if _, err := io.WriteString(p, "caf=C3=A9"); err != nil {
		return err
	}
	p, err = w.CreatePart(nil)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(p, "plain"); err != nil {
		return err
	}
	return w.Close()
}

// end::write-parts[]

// tag::read-parts[]
func readParts(
	w io.Writer, next func() (*multipart.Part, error),
) error {
	for {
		p, err := next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		body, err := io.ReadAll(p)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "  %v %q\n", p.Header, body)
	}
}

// end::read-parts[]

func run(w io.Writer) error {
	// tag::parts-use[]
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	if err := writeParts(mw); err != nil {
		return err
	}
	fmt.Fprintln(w, "NextPart")
	r := multipart.NewReader(bytes.NewReader(b.Bytes()), mw.Boundary())
	if err := readParts(w, r.NextPart); err != nil {
		return err
	}
	fmt.Fprintln(w, "NextRawPart")
	r = multipart.NewReader(bytes.NewReader(b.Bytes()), mw.Boundary())
	return readParts(w, r.NextRawPart)
	// end::parts-use[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
