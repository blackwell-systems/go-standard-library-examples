package transport

import (
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const bound = 5 * time.Second

func clientFor(t *testing.T, limit int) *http.Client {
	t.Helper()
	tr := &http.Transport{MaxConnsPerHost: limit}
	t.Cleanup(tr.CloseIdleConnections)
	return &http.Client{Transport: tr, Timeout: bound}
}

func TestReuseAndCloseIdle(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "record") }))
	defer s.Close()
	c := clientFor(t, 1)
	// tag::reuse[]
	fetch := func() (bool, error) {
		var reused atomic.Bool
		req, err := http.NewRequest("GET", s.URL, nil)
		if err != nil {
			return false, err
		}
		trace := &httptrace.ClientTrace{
			GotConn: func(i httptrace.GotConnInfo) {
				reused.Store(i.Reused)
			},
		}
		ctx := httptrace.WithClientTrace(req.Context(), trace)
		resp, err := c.Do(req.WithContext(ctx))
		if err != nil {
			return false, err
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		if err == nil && string(b) != "record" {
			err = fmt.Errorf("unexpected record: %q", b)
		}
		return reused.Load(), err
	}
	// end::reuse[]
	for i, want := range []bool{false, true, false} {
		if i == 2 {
			c.CloseIdleConnections()
		}
		got, err := fetch()
		if err != nil || got != want {
			t.Fatalf("request %d: reused=%v err=%v", i, got, err)
		}
	}
}

func TestPoolWaitCancellation(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/hold" {
			close(entered)
			<-release
		}
		fmt.Fprint(w, "ok")
	}))
	defer s.Close()
	defer unblock()
	c := clientFor(t, 1)
	first := make(chan error, 1)
	go func() {
		resp, err := c.Get(s.URL + "/hold")
		if err == nil {
			_, err = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
		first <- err
	}()
	select {
	case <-entered:
	case <-time.After(bound):
		t.Fatal("first handler not entered")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	waiting := make(chan struct{})
	var waitingOnce sync.Once
	trace := &httptrace.ClientTrace{GetConn: func(string) { waitingOnce.Do(func() { close(waiting) }) }}
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), "GET", s.URL+"/next", nil)
	if err != nil {
		t.Fatal(err)
	}
	second := make(chan error, 1)
	go func() {
		resp, err := c.Do(req)
		if resp != nil {
			resp.Body.Close()
		}
		second <- err
	}()
	select {
	case <-waiting:
	case <-time.After(bound):
		t.Fatal("no connection acquisition event")
	}
	cancel()
	select {
	case err := <-second:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("waiting request: %v", err)
		}
	case <-time.After(bound):
		t.Fatal("canceled caller did not return")
	}
	unblock()
	select {
	case err := <-first:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(bound):
		t.Fatal("first request did not return")
	}
	resp, err := c.Get(s.URL + "/next")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil || string(b) != "ok" {
		t.Fatalf("next: %q %v", b, err)
	}
}

func TestCompressionPolicy(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept-Encoding") != "gzip" {
			fmt.Fprint(w, "record")
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		z := gzip.NewWriter(w)
		_, _ = io.WriteString(z, "record")
		_ = z.Close()
	}))
	defer s.Close()
	for _, tc := range []struct {
		name                       string
		disable, explicit, decoded bool
	}{
		{"automatic", false, false, true}, {"explicit", false, true, false}, {"disabled", true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tr := &http.Transport{DisableCompression: tc.disable}
			defer tr.CloseIdleConnections()
			c := &http.Client{Transport: tr, Timeout: bound}
			req, err := http.NewRequest("GET", s.URL, nil)
			if err != nil {
				t.Fatal(err)
			}
			if tc.explicit {
				req.Header.Set("Accept-Encoding", "gzip")
			}
			resp, err := c.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.Uncompressed != tc.decoded {
				t.Fatalf("Uncompressed=%v", resp.Uncompressed)
			}
			var reader io.Reader = resp.Body
			if tc.explicit {
				if resp.Header.Get("Content-Encoding") != "gzip" {
					t.Fatal("missing encoding")
				}
				z, err := gzip.NewReader(reader)
				if err != nil {
					t.Fatal(err)
				}
				defer z.Close()
				reader = z
			} else if resp.Header.Get("Content-Encoding") != "" {
				t.Fatal("unexpected encoding")
			}
			b, err := io.ReadAll(reader)
			if err != nil || string(b) != "record" {
				t.Fatalf("body: %q %v", b, err)
			}
		})
	}
}

func TestResponseHeaderTimeout(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { close(entered); <-release; fmt.Fprint(w, "late") }))
	defer s.Close()
	defer unblock()
	tr := &http.Transport{ResponseHeaderTimeout: 500 * time.Millisecond}
	defer tr.CloseIdleConnections()
	c := &http.Client{Transport: tr, Timeout: bound}
	result := make(chan error, 1)
	go func() {
		resp, err := c.Get(s.URL)
		if resp != nil {
			resp.Body.Close()
		}
		result <- err
	}()
	select {
	case <-entered:
	case <-time.After(bound):
		t.Fatal("handler not entered")
	}
	select {
	case err := <-result:
		var ne net.Error
		if !errors.As(err, &ne) || !ne.Timeout() {
			t.Fatalf("expected header timeout, got %v", err)
		}
	case <-time.After(bound):
		t.Fatal("missing timeout")
	}
}
