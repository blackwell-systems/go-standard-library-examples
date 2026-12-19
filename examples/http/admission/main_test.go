package main

import (
	"bytes"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var terminal = errors.New("fixture read failure")

type terminalBody struct{ done bool }

func (r *terminalBody) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	r.done = true
	return copy(p, `{"name":"oak"}`), terminal
}
func (*terminalBody) Close() error { return nil }
func TestBoundedAdmission(t *testing.T) {
	p := `{"name":"oak"}`
	for _, x := range []struct {
		body      string
		limit     int64
		ok, large bool
	}{{p, int64(len(p)), true, false}, {p, int64(len(p) - 1), false, true}, {p + " ", int64(len(p)), false, true}, {p + " {}", 64, false, false}, {`{"name":""}`, 64, false, false}, {p + "\n", 64, true, false}} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(x.body))
		v, e := admit(httptest.NewRecorder(), r, x.limit)
		var size *http.MaxBytesError
		if (e == nil) != x.ok || errors.As(e, &size) != x.large || x.large && size.Limit != x.limit || e != nil && v != (record{}) || e == nil && v.Name != "oak" {
			t.Fatalf("case %q: %+v %v", x.body, v, e)
		}
	}
	r := httptest.NewRequest("POST", "/", nil)
	r.Body = &terminalBody{}
	v, e := admit(httptest.NewRecorder(), r, 64)
	if !errors.Is(e, terminal) || v != (record{}) {
		t.Fatal("terminal error must reject complete-looking prefix", e)
	}
}
func TestMaxBytesReaderVsLimit(t *testing.T) {
	for _, limit := range []int64{0, -1, 3} {
		r := http.MaxBytesReader(httptest.NewRecorder(), io.NopCloser(strings.NewReader("abcd")), limit)
		p, e := io.ReadAll(r)
		r.Close()
		var size *http.MaxBytesError
		n := max(limit, 0)
		if int64(len(p)) != n || !errors.As(e, &size) || size.Limit != n {
			t.Fatal(p, e)
		}
	}
	p, e := io.ReadAll(io.LimitReader(strings.NewReader("abcd"), 3))
	if e != nil || string(p) != "abc" {
		t.Fatal(e)
	}
}
func TestFormPrecedenceAndErrors(t *testing.T) {
	r := httptest.NewRequest("POST", "/?name=query&name=second", strings.NewReader("name=body&empty="))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if e := r.ParseForm(); e != nil {
		t.Fatal(e)
	}
	if r.FormValue("name") != "body" || r.PostFormValue("name") != "body" || strings.Join(r.Form["name"], ",") != "body,query,second" || !r.PostForm.Has("empty") {
		t.Fatal(r.Form)
	}
	r = httptest.NewRequest("POST", "/?ok=yes&bad=%zz", strings.NewReader("name=body"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if e := r.ParseForm(); e == nil || r.FormValue("name") != "body" {
		t.Fatal("partial parse", e)
	}
	r = httptest.NewRequest("POST", "/?ok=yes&bad=%zz", strings.NewReader("name=body"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if r.FormValue("name") != "body" {
		t.Fatal("convenience hides parse error")
	}
}
func multipartRequest(t *testing.T) *http.Request {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	f, e := w.CreateFormFile("data", "fixture.txt")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write([]byte("oak")); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	r := httptest.NewRequest("POST", "/", &b)
	r.Header.Set("Content-Type", w.FormDataContentType())
	return r
}
func TestMultipartOwnership(t *testing.T) {
	r := multipartRequest(t)
	if e := r.ParseMultipartForm(0); e != nil {
		t.Fatal(e)
	}
	form := r.MultipartForm
	t.Cleanup(func() {
		if e := form.RemoveAll(); e != nil {
			t.Error(e)
		}
	})
	f, h, e := r.FormFile("data")
	if e != nil {
		t.Fatal(e)
	}
	p, e := io.ReadAll(f)
	if ce := f.Close(); ce != nil {
		t.Fatal(ce)
	}
	if e != nil || string(p) != "oak" || h.Size != 3 {
		t.Fatal(h, e)
	}
	if _, e = r.MultipartReader(); e == nil {
		t.Fatal("mixed modes")
	}
	r = multipartRequest(t)
	mr, e := r.MultipartReader()
	if e != nil {
		t.Fatal(e)
	}
	part, e := mr.NextPart()
	if e != nil {
		t.Fatal(e)
	}
	p, e = io.ReadAll(part)
	if ce := part.Close(); ce != nil {
		t.Fatal(ce)
	}
	if e != nil || string(p) != "oak" {
		t.Fatal(e)
	}
	if _, e = mr.NextPart(); e != io.EOF {
		t.Fatal(e)
	}
	if e = r.ParseMultipartForm(0); e == nil {
		t.Fatal("mixed modes")
	}
}
