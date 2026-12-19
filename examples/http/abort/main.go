package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"time"
)

// tag::recover[]
func logPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				v := recover()
				if v == nil {
					return
				}
				if v != http.ErrAbortHandler {
					log.Printf("handler panic: %v", v)
				}
				panic(http.ErrAbortHandler)
			}()
			next.ServeHTTP(w, r)
		})
}

// end::recover[]

// tag::swallow[]
func swallowPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			defer func() { _ = recover() }()
			next.ServeHTTP(w, r)
		})
}

// end::swallow[]

// tag::broken[]
func broken(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "oak")
	_ = http.NewResponseController(w).Flush()
	panic(http.ErrAbortHandler)
}

// end::broken[]

func get(w io.Writer, label string, h http.Handler) error {
	srv := httptest.NewServer(h)
	defer srv.Close()
	c := srv.Client()
	c.Timeout = 5 * time.Second
	resp, err := c.Get(srv.URL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<10))
	fmt.Fprintf(w, "%s: %d %q, error %v\n", label,
		resp.StatusCode, b, err)
	return nil
}

func run(w io.Writer) error {
	upstream := httptest.NewServer(http.HandlerFunc(broken))
	defer upstream.Close()
	target, err := url.Parse(upstream.URL)
	if err != nil {
		return err
	}
	tr := &http.Transport{}
	defer tr.CloseIdleConnections()
	proxy := &httputil.ReverseProxy{
		Transport: tr,
		Rewrite:   func(r *httputil.ProxyRequest) { r.SetURL(target) },
		ErrorLog:  log.New(io.Discard, "", 0),
	}
	for _, x := range []struct {
		label string
		h     http.Handler
	}{
		{"logPanics", logPanics(proxy)},
		{"swallowPanics", swallowPanics(proxy)},
	} {
		if err := get(w, x.label, x.h); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
