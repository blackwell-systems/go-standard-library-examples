package multipartfixture

import (
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"net/textproto"
	"strings"
	"testing"
)

func packet(t *testing.T) string {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	if err := w.SetBoundary("fixture-boundary"); err != nil {
		t.Fatal(err)
	}
	h := textproto.MIMEHeader{"Content-Transfer-Encoding": {"quoted-printable"}}
	part, err := w.CreatePart(h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.WriteString(part, "caf=C3=A9"); err != nil {
		t.Fatal(err)
	}
	second, err := w.CreateFormField("next")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.WriteString(part, "late"); err == nil {
		t.Fatal("previous writer still accepted bytes")
	}
	if _, err = io.WriteString(second, "record"); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestRawVersusDecodedPart(t *testing.T) {
	data := packet(t)
	for _, raw := range []bool{false, true} {
		r := multipart.NewReader(strings.NewReader(data), "fixture-boundary")
		next := r.NextPart
		want, coding := "caf\u00e9", ""
		if raw {
			next = r.NextRawPart
			want, coding = "caf=C3=A9", "quoted-printable"
		}
		p, err := next()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(p)
		if err != nil || string(b) != want || p.Header.Get("Content-Transfer-Encoding") != coding {
			t.Fatal(raw, string(b), p.Header, err)
		}
		p, err = next()
		if err != nil || p.FormName() != "next" {
			t.Fatal(p, err)
		}
		b, err = io.ReadAll(p)
		if err != nil || string(b) != "record" {
			t.Fatal(string(b), err)
		}
		if _, err = next(); err != io.EOF {
			t.Fatal(err)
		}
	}
}

func TestMissingClosingBoundary(t *testing.T) {
	data := "--fixture\r\nContent-Type: text/plain\r\n\r\nrecord"
	r := multipart.NewReader(strings.NewReader(data), "fixture")
	p, err := r.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(p)
	if string(b) != "record" || err == nil || err == io.EOF {
		t.Fatal(string(b), err)
	}
}

func TestMaterializedForm(t *testing.T) {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	if err := w.SetBoundary("form-boundary"); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteField("tag", "oak"); err != nil {
		t.Fatal(err)
	}
	p, err := w.CreateFormFile("file", "record.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.WriteString(p, "record"); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	typ, params, err := mime.ParseMediaType(w.FormDataContentType())
	if err != nil || typ != "multipart/form-data" || params["boundary"] != w.Boundary() {
		t.Fatal(typ, params, err)
	}
	r := multipart.NewReader(&b, params["boundary"])
	form, err := r.ReadForm(0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if e := form.RemoveAll(); e != nil {
			t.Error(e)
		}
	}()
	if len(form.Value["tag"]) != 1 || form.Value["tag"][0] != "oak" || len(form.File["file"]) != 1 {
		t.Fatal(form)
	}
	fh := form.File["file"][0]
	if fh.Filename != "record.txt" || fh.Size != 6 {
		t.Fatal(fh)
	}
	f, err := fh.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got := make([]byte, 3)
	if _, err = f.ReadAt(got, 2); err != nil || string(got) != "cor" {
		t.Fatal(string(got), err)
	}
}
