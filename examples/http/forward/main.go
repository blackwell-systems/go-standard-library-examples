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
	"strings"
)

// tag::proxy[]
func newProxy(target *url.URL,
	tr http.RoundTripper) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Transport: tr,
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.SetXForwarded()
			r.Out.Header.Del("X-Real-Ip")
			r.Out.Header.Set("X-Edge", "edge-1")
		},
		ErrorHandler: func(w http.ResponseWriter,
			r *http.Request, err error) {
			log.Printf("proxy: %s: %v", r.URL.Host, err)
			http.Error(w, "upstream unavailable",
				http.StatusBadGateway)
		},
	}
}

// end::proxy[]

// tag::confine[]
func rejectDotElements(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			for elem := range strings.SplitSeq(r.URL.Path, "/") {
				if elem == "." || elem == ".." {
					http.Error(w, "invalid path",
						http.StatusBadRequest)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
}

// end::confine[]

func backend(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/public/busy" {
		http.Error(w, "busy", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "path %s\n", r.URL.Path)
	for _, name := range []string{
		"X-Forwarded-For", "X-Forwarded-Host", "X-Real-Ip", "X-Edge",
	} {
		fmt.Fprintf(w, "  %s: %q\n", name, r.Header.Values(name))
	}
}

// tag::send[]
func send(w io.Writer, h http.Handler, target string) {
	r := httptest.NewRequest("GET", target, nil)
	r.RemoteAddr = "192.0.2.10:4321"
	r.Header.Set("X-Forwarded-For", "203.0.113.5")
	r.Header.Set("X-Real-Ip", "203.0.113.5")
	r.Header.Set("X-Edge", "forged")
	r.Header.Set("Connection", "X-Edge")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	fmt.Fprintf(w, "%d %s", rec.Code, rec.Body)
}

// end::send[]

func run(w io.Writer) error {
	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)
	srv := httptest.NewServer(http.HandlerFunc(backend))
	defer srv.Close()
	// tag::requests[]
	target, err := url.Parse(srv.URL + "/public")
	if err != nil {
		return err
	}
	tr := &http.Transport{}
	defer tr.CloseIdleConnections()
	proxy := newProxy(target, tr)
	guarded := rejectDotElements(proxy)
	send(w, guarded, "http://www.example.com/records")
	send(w, proxy, "http://www.example.com/%2e%2e/private")
	send(w, guarded, "http://www.example.com/%2e%2e/private")
	send(w, guarded, "http://www.example.com/busy")
	srv.Close()
	send(w, guarded, "http://www.example.com/records")
	// end::requests[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
