package message

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type countedBody struct {
	io.Reader
	closed int
}

func (b *countedBody) Close() error { b.closed++; return nil }

func TestRequestTargetAndFraming(t *testing.T) {
	for _, proxy := range []bool{false, true} {
		b := &countedBody{Reader: strings.NewReader("oak")}
		r, e := http.NewRequest("POST", "http://fixture.test/records?q=1", b)
		if e != nil {
			t.Fatal(e)
		}
		r.Header.Set("Content-Length", "999") // Framing is derived from Request fields.
		var out bytes.Buffer
		if proxy {
			e = r.WriteProxy(&out)
		} else {
			e = r.Write(&out)
		}
		if e != nil || b.closed != 1 {
			t.Fatal(e, b.closed)
		}
		parsed, e := http.ReadRequest(bufio.NewReader(&out))
		if e != nil {
			t.Fatal(e)
		}
		p, e := io.ReadAll(parsed.Body)
		parsed.Body.Close()
		want := "/records?q=1"
		if proxy {
			want = "http://fixture.test" + want
		}
		if e != nil || string(p) != "oak" || parsed.RequestURI != want || parsed.Host != "fixture.test" || len(parsed.TransferEncoding) != 1 || parsed.TransferEncoding[0] != "chunked" {
			t.Fatal(parsed.RequestURI, parsed.Host, string(p), parsed.TransferEncoding, e)
		}
	}
}

func TestResponseParserNeedsMethod(t *testing.T) {
	const raw = "HTTP/1.1 200 OK\r\nContent-Length: 3\r\n\r\n"
	r, e := http.ReadResponse(bufio.NewReader(strings.NewReader(raw)), &http.Request{Method: "HEAD"})
	if e != nil {
		t.Fatal(e)
	}
	p, e := io.ReadAll(r.Body)
	r.Body.Close()
	if e != nil || len(p) != 0 || r.ContentLength != 3 {
		t.Fatal(p, e, r.ContentLength)
	}
	r, e = http.ReadResponse(bufio.NewReader(strings.NewReader(raw)), nil)
	if e != nil {
		t.Fatal(e)
	}
	p, e = io.ReadAll(r.Body)
	r.Body.Close()
	if len(p) != 0 || !errors.Is(e, io.ErrUnexpectedEOF) {
		t.Fatal(p, e)
	}
}

func TestResponseWriteAndLocation(t *testing.T) {
	body := &countedBody{Reader: strings.NewReader("oak")}
	req, e := http.NewRequest("GET", "https://fixture.test/records/old", nil)
	if e != nil {
		t.Fatal(e)
	}
	r := &http.Response{StatusCode: 201, ProtoMajor: 1, ProtoMinor: 1, Header: http.Header{"Location": []string{"new"}}, ContentLength: 3, Body: body}
	var wire bytes.Buffer
	if e = r.Write(&wire); e != nil || body.closed != 1 {
		t.Fatal(e, body.closed)
	}
	parsed, e := http.ReadResponse(bufio.NewReader(&wire), req)
	if e != nil {
		t.Fatal(e)
	}
	p, e := io.ReadAll(parsed.Body)
	parsed.Body.Close()
	if e != nil || string(p) != "oak" || parsed.StatusCode != 201 {
		t.Fatal(p, e, parsed.StatusCode)
	}
	loc, e := parsed.Location()
	if e != nil || loc.String() != "https://fixture.test/records/new" {
		t.Fatal(loc, e)
	}
	parsed.Header.Del("Location")
	if _, e = parsed.Location(); !errors.Is(e, http.ErrNoLocation) {
		t.Fatal(e)
	}
}

func TestHeaderRepresentation(t *testing.T) {
	h := make(http.Header)
	h.Add("x-record", "one")
	h.Add("X-Record", "two")
	h.Set("Authorization", "synthetic")
	c := h.Clone()
	c.Values("x-record")[0] = "copy"
	if h.Get("X-Record") != "one" || c.Get("X-Record") != "copy" {
		t.Fatal(h, c)
	}
	var out bytes.Buffer
	if e := h.WriteSubset(&out, map[string]bool{"Authorization": true}); e != nil {
		t.Fatal(e)
	}
	if out.String() != "X-Record: one\r\nX-Record: two\r\n" {
		t.Fatal(out.String())
	}
	out.Reset()
	if e := h.Write(&out); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(out.String(), "Authorization: synthetic\r\n") {
		t.Fatal("field missing")
	}
	if http.CanonicalHeaderKey("accept-encoding") != "Accept-Encoding" {
		t.Fatal("canonical name")
	}
	if http.StatusText(201) == "" || http.StatusText(999) != "" {
		t.Fatal("status text")
	}
	if major, minor, ok := http.ParseHTTPVersion("HTTP/1.1"); !ok || major != 1 || minor != 1 {
		t.Fatal(major, minor, ok)
	}
	if _, _, ok := http.ParseHTTPVersion("HTTP/2"); ok {
		t.Fatal("missing minor accepted")
	}
}
