package client

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRedirectReplay(t *testing.T) {
	for _, code := range []int{302, 303, 307, 308} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/start" {
					http.Redirect(w, r, "/end", code)
					return
				}
				b, e := io.ReadAll(r.Body)
				if e != nil {
					t.Error(e)
					return
				}
				_, _ = io.WriteString(w, r.Method+":"+string(b))
			}))
			defer s.Close()
			c := s.Client()
			c.Timeout = 2 * time.Second
			for _, replay := range []bool{true, false} {
				var body io.Reader = strings.NewReader("record")
				if !replay {
					body = io.NopCloser(body)
				}
				req, e := http.NewRequest("POST", s.URL+"/start", body)
				if e != nil {
					t.Fatal(e)
				}
				res, e := c.Do(req)
				if e != nil {
					t.Fatal(e)
				}
				b, e := io.ReadAll(res.Body)
				ce := res.Body.Close()
				if e != nil || ce != nil {
					t.Fatal(e, ce)
				}
				if code == 302 || code == 303 {
					if string(b) != "GET:" || res.StatusCode != 200 {
						t.Fatal(res.StatusCode, string(b))
					}
				} else if replay {
					if string(b) != "POST:record" || res.StatusCode != 200 {
						t.Fatal(res.StatusCode, string(b))
					}
				} else if res.StatusCode != code {
					t.Fatal(res.StatusCode)
				}
			}
		})
	}
}
func TestRedirectOwnership(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/next", 302) }))
	defer s.Close()
	c := s.Client()
	c.Timeout = 2 * time.Second
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, e := c.Get(s.URL)
	if e != nil {
		t.Fatal(e)
	}
	if res.StatusCode != 302 {
		t.Fatal(res.StatusCode)
	}
	if _, e = io.ReadAll(res.Body); e != nil {
		t.Fatal(e)
	}
	if e = res.Body.Close(); e != nil {
		t.Fatal(e)
	}
	denied := errors.New("redirect refused")
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return denied }
	res, e = c.Get(s.URL)
	if !errors.Is(e, denied) || res == nil {
		t.Fatal(res, e)
	}
	if _, e = res.Body.Read(make([]byte, 1)); e == nil {
		t.Fatal("expected closed body")
	}
}
func TestCancellationDuringBody(t *testing.T) {
	started := make(chan struct{})
	done := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(done)
		_, _ = io.WriteString(w, "prefix")
		w.(http.Flusher).Flush()
		close(started)
		<-r.Context().Done()
	}))
	defer s.Close()
	c := s.Client()
	c.Timeout = 3 * time.Second
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "GET", s.URL, nil)
	if e != nil {
		t.Fatal(e)
	}
	res, e := c.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	<-started
	prefix := make([]byte, 6)
	if _, e = io.ReadFull(res.Body, prefix); e != nil || string(prefix) != "prefix" {
		t.Fatal(string(prefix), e)
	}
	cancel()
	if _, e = io.ReadAll(res.Body); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not observe cancellation")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestStatusIsNotTransportError(t *testing.T) {
	var calls atomic.Int32
	c := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		return &http.Response{StatusCode: 503, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("unavailable")), Request: r}, nil
	})}
	res, e := c.Get("https://example.invalid/")
	if e != nil || res.StatusCode != 503 {
		t.Fatal(res, e)
	}
	defer res.Body.Close()
	if calls.Load() != 1 {
		t.Fatal(calls.Load())
	}
}
