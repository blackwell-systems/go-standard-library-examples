package diagnostics

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httputil"
	"strings"
	"testing"
)

func TestDumpBodyOwnership(t *testing.T) {
	req, err := http.NewRequest("POST", "http://fixture.invalid/record", strings.NewReader("oak"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "synthetic-credential")
	copyReq := req.Clone(req.Context())
	copyReq.Header.Del("Authorization")
	// tag::safe-diagnostic[]
	dump, err := httputil.DumpRequestOut(copyReq, false)
	// end::safe-diagnostic[]
	if err != nil || bytes.Contains(dump, []byte("synthetic-credential")) || bytes.Contains(dump, []byte("oak")) {
		t.Fatal("metadata-only diagnostic", err)
	}
	if req.Header.Get("Authorization") == "" {
		t.Fatal("mutated original")
	}
	p, err := io.ReadAll(req.Body)
	if closeErr := req.Body.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil || string(p) != "oak" {
		t.Fatal("body changed", err)
	}
	res := &http.Response{StatusCode: 200, Status: "200 OK", Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1, Header: make(http.Header), ContentLength: 3, Body: io.NopCloser(strings.NewReader("oak"))}
	dump, err = httputil.DumpResponse(res, true)
	if err != nil || !bytes.HasSuffix(dump, []byte("oak")) {
		t.Fatal("response dump", err)
	}
	p, err = io.ReadAll(res.Body)
	if closeErr := res.Body.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil || string(p) != "oak" {
		t.Fatal("restored response", err)
	}
}
func TestChunkAdapters(t *testing.T) {
	var b bytes.Buffer
	w := httputil.NewChunkedWriter(&b)
	if _, err := io.WriteString(w, "oak"); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "leaf"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if got := b.String(); got != "3\r\noak\r\n4\r\nleaf\r\n0\r\n" {
		t.Fatalf("%q", got)
	}
	b.WriteString("\r\n")
	p, err := io.ReadAll(httputil.NewChunkedReader(&b))
	if err != nil || string(p) != "oakleaf" {
		t.Fatal(string(p), err)
	}
	p, err = io.ReadAll(httputil.NewChunkedReader(strings.NewReader("4\r\noak")))
	if err == nil || string(p) != "oak" {
		t.Fatal("truncation", string(p), err)
	}
}
