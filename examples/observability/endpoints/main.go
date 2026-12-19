package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	httppprof "net/http/pprof"
	"net/url"
	"os"
	"strconv"
)

// tag::diagnostic-admission[]
// admit passes on only requests with one duration of 1 or 2 seconds.
func admit(next http.Handler) http.Handler {
	serve := func(w http.ResponseWriter, r *http.Request) {
		q, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil || len(q) != 1 || len(q["seconds"]) != 1 {
			http.Error(w, "invalid query", http.StatusBadRequest)
			return
		}
		n, err := strconv.Atoi(q.Get("seconds"))
		if err != nil || n < 1 || n > 2 {
			http.Error(w, "invalid duration", http.StatusBadRequest)
			return
		}
		next.ServeHTTP(w, r)
	}
	return http.HandlerFunc(serve)
}

// end::diagnostic-admission[]

// tag::diagnostic-mux[]
func diagnostics() *http.ServeMux {
	cpu := http.HandlerFunc(httppprof.Profile)
	mux := http.NewServeMux()
	mux.Handle("GET /diagnostic/cpu", admit(cpu))
	mux.Handle("GET /diagnostic/threads",
		httppprof.Handler("threadcreate"))
	return mux
}

// end::diagnostic-mux[]

func run(w io.Writer) error {
	// tag::diagnostic-requests[]
	mux := diagnostics()
	for _, request := range [][2]string{
		{"GET", "/diagnostic/threads"},
		{"GET", "/diagnostic/cpu"},
		{"GET", "/diagnostic/cpu?seconds=600"},
		{"GET", "/diagnostic/cpu?seconds=1&seconds=600"},
		{"POST", "/diagnostic/cpu?seconds=1"},
		{"GET", "/debug/pprof/"},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(
			request[0], request[1], nil))
		fmt.Fprintln(w, rec.Code, request[0], request[1])
	}
	// end::diagnostic-requests[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
