package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

func TestCloneAndReplay(t *testing.T) {
	r, e := http.NewRequest(http.MethodPost, "https://fixture.test/record", strings.NewReader("oak"))
	if e != nil {
		t.Fatal(e)
	}
	defer r.Body.Close()
	r.Header.Set("X-Record", "original")
	r.Trailer = http.Header{"X-End": {"old"}}
	r.TransferEncoding = []string{"chunked"}
	c := r.Clone(context.Background())
	c.Header["X-Record"][0] = "copy"
	c.URL.Path = "/new"
	c.Trailer["X-End"][0] = "new"
	c.TransferEncoding[0] = "fixture"
	if r.Header.Get("X-Record") != "original" || r.URL.Path != "/record" || r.Trailer.Get("X-End") != "old" || r.TransferEncoding[0] != "chunked" || r.Body != c.Body {
		t.Fatal("clone contract")
	}
	shallow := r.WithContext(context.Background())
	shallow.Header.Set("X-Record", "shared")
	if r.Header.Get("X-Record") != "shared" {
		t.Fatal("WithContext must share header")
	}
	b := make([]byte, 1)
	if _, e = io.ReadFull(c.Body, b); e != nil || string(b) != "o" {
		t.Fatal(e)
	}
	p, e := io.ReadAll(r.Body)
	if e != nil || string(p) != "ak" {
		t.Fatal("shared body", e)
	}
	if r.ContentLength != 3 || r.GetBody == nil {
		t.Fatal("replay configuration")
	}
	fresh, e := r.GetBody()
	if e != nil {
		t.Fatal(e)
	}
	defer fresh.Close()
	p, e = io.ReadAll(fresh)
	if e != nil || string(p) != "oak" {
		t.Fatal(e)
	}
	empty, e := http.NewRequest("", "https://fixture.test/", strings.NewReader(""))
	if e != nil || empty.Method != http.MethodGet || empty.Body != http.NoBody {
		t.Fatal("empty body", e)
	}
	opaque, e := http.NewRequest(http.MethodPost, "https://fixture.test/", io.LimitReader(strings.NewReader("oak"), 3))
	if e != nil {
		t.Fatal(e)
	}
	defer opaque.Body.Close()
	if opaque.GetBody != nil || opaque.ContentLength != 0 {
		t.Fatal("unknown length/replay")
	}
}
func TestRecorderSnapshot(t *testing.T) {
	w := httptest.NewRecorder()
	reply(w, httptest.NewRequest(http.MethodGet, "/", nil))
	res := w.Result()
	defer res.Body.Close()
	p, e := io.ReadAll(res.Body)
	if e != nil || res.StatusCode != 201 || res.Header.Get("X-Phase") != "before" || w.Header().Get("X-Phase") != "after" || res.Trailer.Get("X-Complete") != "yes" || string(p) != "record" {
		t.Fatal("snapshot", e)
	}
	w = httptest.NewRecorder()
	_, _ = w.Write([]byte("body"))
	if w.Result().StatusCode != 200 {
		t.Fatal("implicit status")
	}
}
func TestWireCommitAndTrailer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(reply))
	defer srv.Close()
	c := srv.Client()
	c.Timeout = 3 * time.Second
	res, e := c.Get(srv.URL)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	if res.ProtoMajor != 1 || res.StatusCode != 201 || res.Header.Get("X-Phase") != "before" || res.Trailer.Get("X-Complete") != "" {
		t.Fatal("initial wire response")
	}
	p, e := io.ReadAll(io.LimitReader(res.Body, 32))
	if e != nil || string(p) != "record" || res.Trailer.Get("X-Complete") != "yes" {
		t.Fatal("wire completion", e)
	}
}
func TestInformationalAndHead(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Stage", "hint")
		w.WriteHeader(http.StatusEarlyHints)
		w.Header().Set("X-Stage", "final")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, "body")
	}))
	defer srv.Close()
	c := srv.Client()
	c.Timeout = 3 * time.Second
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		seen := make(chan int, 2)
		req, e := http.NewRequest(method, srv.URL, nil)
		if e != nil {
			t.Fatal(e)
		}
		req = req.WithContext(httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{Got1xxResponse: func(code int, h textproto.MIMEHeader) error {
			if h.Get("X-Stage") != "hint" {
				return fmt.Errorf("hint header: %v", h)
			}
			seen <- code
			return nil
		}}))
		res, e := c.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		p, e := io.ReadAll(io.LimitReader(res.Body, 16))
		res.Body.Close()
		if e != nil || res.StatusCode != 201 || res.Header.Get("X-Stage") != "final" {
			t.Fatal("final", e)
		}
		want := "body"
		if method == http.MethodHead {
			want = ""
		}
		if string(p) != want {
			t.Fatal("body", string(p))
		}
		select {
		case code := <-seen:
			if code != 103 {
				t.Fatal(code)
			}
		default:
			t.Fatal("missing informational response")
		}
	}
}
func TestNoBodyStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
		n, e := w.Write([]byte("invalid"))
		if n != 0 || e != http.ErrBodyNotAllowed {
			t.Errorf("write: %d %v", n, e)
		}
	}))
	defer srv.Close()
	c := srv.Client()
	c.Timeout = 3 * time.Second
	res, e := c.Get(srv.URL)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	p, e := io.ReadAll(res.Body)
	if e != nil || res.StatusCode != 204 || len(p) != 0 {
		t.Fatal(e)
	}
}
