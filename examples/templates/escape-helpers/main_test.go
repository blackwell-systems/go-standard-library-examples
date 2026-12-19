package main

import (
	"bytes"
	"errors"
	"html"
	htmltemplate "html/template"
	"io"
	"testing"
	"text/template"
)

func TestEntityRoundTrip(t *testing.T) {
	for _, s := range []string{"A&B", "<oak>", `"'`, "café β"} {
		if got := html.UnescapeString(html.EscapeString(s)); got != s {
			t.Fatal(s, got)
		}
	}
	if got := html.EscapeString(html.UnescapeString("&#65;")); got != "A" {
		t.Fatal(got)
	}
}

func TestHelpers(t *testing.T) {
	for _, s := range []string{"A&B", `"oak"`, "café β"} {
		var h, j bytes.Buffer
		template.HTMLEscape(&h, []byte(s))
		template.JSEscape(&j, []byte(s))
		if h.String() != template.HTMLEscapeString(s) || h.String() != template.HTMLEscaper(s) || h.String() != htmltemplate.HTMLEscapeString(s) || h.String() != htmltemplate.HTMLEscaper(s) {
			t.Fatal("HTML helper mismatch", s)
		}
		if j.String() != template.JSEscapeString(s) || j.String() != template.JSEscaper(s) || j.String() != htmltemplate.JSEscapeString(s) || j.String() != htmltemplate.JSEscaper(s) {
			t.Fatal("JS helper mismatch", s)
		}
		h.Reset()
		j.Reset()
		htmltemplate.HTMLEscape(&h, []byte(s))
		htmltemplate.JSEscape(&j, []byte(s))
		if h.String() != template.HTMLEscapeString(s) || j.String() != template.JSEscapeString(s) {
			t.Fatal("writer wrapper mismatch", s)
		}
	}
	if got := template.URLQueryEscaper("A&B"); got != "A%26B" || got != htmltemplate.URLQueryEscaper("A&B") {
		t.Fatal(got)
	}
}

type failingSink struct{ calls int }

func (s *failingSink) Write([]byte) (int, error) {
	s.calls++
	return 0, io.ErrClosedPipe
}

func TestWriterError(t *testing.T) {
	s := &failingSink{}
	if err := run(s); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	for _, f := range []func(io.Writer, []byte){template.HTMLEscape, template.JSEscape, htmltemplate.HTMLEscape, htmltemplate.JSEscape} {
		s := &failingSink{}
		f(s, []byte(`A&"B`)) // no returned error
		if s.calls == 0 {
			t.Fatal("expected attempted write")
		}
	}
}
