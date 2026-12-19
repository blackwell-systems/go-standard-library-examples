package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
)

// tag::routes[]
func routes() *http.ServeMux {
	m := http.NewServeMux()
	m.HandleFunc("GET /records/{id}", recordID)
	m.HandleFunc("GET /records/latest", latest)
	m.HandleFunc("POST /archive/{path...}", archive)
	return m
}

func recordID(w http.ResponseWriter, r *http.Request) {
	plain(w, r.PathValue("id"))
}

func latest(w http.ResponseWriter, r *http.Request) {
	plain(w, "latest record")
}

func archive(w http.ResponseWriter, r *http.Request) {
	plain(w, r.PathValue("path"))
}

func plain(w http.ResponseWriter, s string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	fmt.Fprint(w, s)
}

// end::routes[]

func show(w io.Writer, h http.Handler, method, target string) {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	resp := rec.Result()
	fmt.Fprintf(w, "%-4s %-22s %d", method, target, resp.StatusCode)
	for _, name := range []string{"Allow", "Location"} {
		if v := resp.Header.Get(name); v != "" {
			fmt.Fprintf(w, " %s: %s", name, v)
		}
	}
	if resp.StatusCode == http.StatusOK {
		fmt.Fprintf(w, " %q", strings.TrimSpace(rec.Body.String()))
	}
	fmt.Fprintln(w)
}

func run(w io.Writer) error {
	// tag::table[]
	m := routes()
	show(w, m, "GET", "/records/oak%2Fleaf")
	show(w, m, "GET", "/records/latest")
	show(w, m, "GET", "/records/oak/leaf")
	show(w, m, "POST", "/records/oak")
	show(w, m, "POST", "/archive/2026/oak")
	show(w, m, "POST", "/archive?dry=1")
	show(w, m, "GET", "/a/../records/latest")

	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		plain(w, "front page")
	})
	show(w, m, "POST", "/records/oak")
	// end::table[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
