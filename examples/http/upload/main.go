package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
)

// tag::upload[]
func upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	err := r.ParseMultipartForm(64 << 10)
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		http.Error(w, "upload too large",
			http.StatusRequestEntityTooLarge)
		return
	case err != nil:
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	f, _, err := r.FormFile("record")
	if err != nil {
		http.Error(w, "record file required",
			http.StatusBadRequest)
		return
	}
	defer f.Close()
	digest(w, f)
}

// end::upload[]

func digest(w http.ResponseWriter, r io.Reader) {
	h := sha256.New()
	n, err := io.Copy(h, r)
	if err != nil {
		http.Error(w, "read failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "%d bytes, SHA-256 %x...\n", n, h.Sum(nil)[:4])
}

func send(field, content string) (*http.Request, error) {
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	p, err := mw.CreateFormFile(field, "record.txt")
	if err != nil {
		return nil, err
	}
	if _, err := io.WriteString(p, content); err != nil {
		return nil, err
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}
	r := httptest.NewRequest("POST", "/records", &b)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	return r, nil
}

func run(w io.Writer) error {
	// tag::uploads[]
	for _, x := range []struct{ field, content string }{
		{"record", "oak"},
		{"other", "oak"},
		{"record", strings.Repeat("x", 1<<20)},
	} {
		r, err := send(x.field, x.content)
		if err != nil {
			return err
		}
		rec := httptest.NewRecorder()
		upload(rec, r)
		fmt.Fprintf(w, "%d %s", rec.Code, rec.Body)
	}
	// end::uploads[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
