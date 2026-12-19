package multipartfixture

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"strings"
	"testing"
)

func TestBoundaryPolicy(t *testing.T) {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for _, s := range []string{"", strings.Repeat("a", 71), "trailing ", "bad\n"} {
		if err := w.SetBoundary(s); err == nil {
			t.Fatal("accepted boundary", s)
		}
	}
	if err := w.SetBoundary("with space"); err != nil {
		t.Fatal(err)
	}
	_, p, err := mime.ParseMediaType(w.FormDataContentType())
	if err != nil || p["boundary"] != "with space" {
		t.Fatal(p, err)
	}
	if err = w.WriteField("tag", "oak"); err != nil {
		t.Fatal(err)
	}
	if err = w.SetBoundary("late"); err == nil {
		t.Fatal("boundary changed after part")
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestAdvanceDiscardsUnreadPart(t *testing.T) {
	const data = "--fixture\r\n\r\noak\r\n--fixture\r\n\r\nelm\r\n--fixture--\r\n"
	r := multipart.NewReader(strings.NewReader(data), "fixture")
	first, err := r.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	one := make([]byte, 1)
	if _, err = io.ReadFull(first, one); err != nil || string(one) != "o" {
		t.Fatal(string(one), err)
	}
	second, err := r.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(second)
	if err != nil || string(b) != "elm" {
		t.Fatal(string(b), err)
	}
	if b, err = io.ReadAll(first); err != nil || len(b) != 0 {
		t.Fatal(string(b), err)
	}
	if _, err = r.NextPart(); err != io.EOF {
		t.Fatal(err)
	}
}

func TestHeaderCountLimit(t *testing.T) {
	t.Setenv("GODEBUG", "multipartmaxheaders=1")
	r := multipart.NewReader(strings.NewReader("--x\r\nX-Tag: one\r\nX-Tag: two\r\n\r\noak\r\n--x--\r\n"), "x")
	if _, err := r.NextPart(); !errors.Is(err, multipart.ErrMessageTooLarge) {
		t.Fatal(err)
	}
	r = multipart.NewReader(strings.NewReader("--x\r\nX-Tag: one\r\n\r\noak\r\n--x--\r\n"), "x")
	if _, err := r.NextPart(); err != nil {
		t.Fatal(err)
	}
}

func TestFormCountLimit(t *testing.T) {
	t.Setenv("GODEBUG", "multipartmaxparts=1")
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	if err := w.SetBoundary("x"); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"one", "two"} {
		if err := w.WriteField("tag", s); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r := multipart.NewReader(&b, "x")
	form, err := r.ReadForm(100)
	if form != nil || !errors.Is(err, multipart.ErrMessageTooLarge) {
		if form != nil {
			form.RemoveAll()
		}
		t.Fatal(form, err)
	}
}
