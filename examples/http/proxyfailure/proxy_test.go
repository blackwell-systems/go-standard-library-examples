package proxyfailure

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type roundFunc func(*http.Request) (*http.Response, error)

func (f roundFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type failingBody struct {
	first  bool
	closed *atomic.Int32
}

func (b *failingBody) Read(p []byte) (int, error) {
	if !b.first {
		b.first = true
		return copy(p, "oak"), nil
	}
	return 0, io.ErrUnexpectedEOF
}
func (b *failingBody) Close() error { b.closed.Add(1); return nil }

func TestCommittedProxyTruncation(t *testing.T) {
	var closed, handled atomic.Int32
	proxy := &httputil.ReverseProxy{Rewrite: func(p *httputil.ProxyRequest) { p.Out.URL.Scheme = "http"; p.Out.URL.Host = "unused.invalid" }, Transport: roundFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Length": []string{"6"}}, ContentLength: 6, Body: &failingBody{closed: &closed}}, nil
	}), FlushInterval: -1, ErrorHandler: func(w http.ResponseWriter, r *http.Request, e error) { handled.Add(1); http.Error(w, "failure", 502) }}
	srv := httptest.NewServer(proxy)
	defer srv.Close()
	c := srv.Client()
	c.Timeout = 3 * time.Second
	res, e := c.Get(srv.URL)
	if e != nil {
		t.Fatal(e)
	}
	b, e := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || string(b) != "oak" || !errors.Is(e, io.ErrUnexpectedEOF) || handled.Load() != 0 || closed.Load() != 1 {
		t.Fatal(res.StatusCode, string(b), e, handled.Load(), closed.Load())
	}
}

func TestLegacyForwardedHeaderHazard(t *testing.T) {
	seen := make(chan string, 1)
	p := &httputil.ReverseProxy{Director: func(r *http.Request) {
		r.URL.Scheme = "http"
		r.URL.Host = "unused.invalid"
		r.Header.Set("X-Edge", "trusted")
	}, Transport: roundFunc(func(r *http.Request) (*http.Response, error) {
		seen <- r.Header.Get("X-Forwarded-For") + "|" + r.Header.Get("X-Edge")
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("ok"))}, nil
	})}
	req := httptest.NewRequest("GET", "http://fixture.test/", nil)
	req.RemoteAddr = "192.0.2.1:1234"
	req.Header.Set("X-Forwarded-For", "192.0.2.99")
	req.Header.Set("Connection", "X-Edge")
	w := httptest.NewRecorder()
	p.ServeHTTP(w, req)
	if w.Code != 200 || <-seen != "192.0.2.99, 192.0.2.1|" {
		t.Fatal(w.Code)
	}
}
