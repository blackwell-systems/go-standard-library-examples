package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func request(t *testing.T, server *httptest.Server) *http.Response {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	req, err := http.NewRequestWithContext(ctx, "GET", server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestPrefixThenCompletion(t *testing.T) {
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	result := make(chan error, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result <- stream(w, r, release)
	}))
	defer server.Close()
	defer unblock()
	resp := request(t, server)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	prefix := make([]byte, 4)
	if _, err := io.ReadFull(resp.Body, prefix); err != nil || string(prefix) != "oak\n" {
		t.Fatalf("prefix %q: %v", prefix, err)
	}
	if resp.Trailer.Get(terminal) != "" {
		t.Fatal("completion arrived before producer released")
	}
	unblock()
	tail, err := finish(resp, 4)
	if err != nil || string(tail) != "ash\n" {
		t.Fatalf("tail %q: %v", tail, err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

func TestTerminalPolicies(t *testing.T) {
	for _, tc := range []struct {
		name     string
		length   string
		complete bool
		limit    int64
		want     error
	}{
		{"normal EOF without marker", "", false, 4, errIncomplete},
		{"truncated HTTP message", "8", false, 8, io.ErrUnexpectedEOF},
		{"over budget", "", true, 3, errBudget},
		{"exact budget", "", true, 4, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.length != "" {
					w.Header().Set("Content-Length", tc.length)
				} else {
					w.Header().Set("Trailer", terminal)
				}
				io.WriteString(w, "oak\n")
				if tc.complete {
					w.Header().Set(terminal, "yes")
				}
			}))
			defer server.Close()
			resp := request(t, server)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status %d", resp.StatusCode)
			}
			data, err := finish(resp, tc.limit)
			if !errors.Is(err, tc.want) || (err != nil && data != nil) {
				t.Fatalf("result %q: %v", data, err)
			}
			if tc.want == nil && string(data) != "oak\n" {
				t.Fatalf("content %q", data)
			}
		})
	}
}
