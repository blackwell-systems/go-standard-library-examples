package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"
)

// tag::record[]
const content = "0123456789"

var modified = time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)

func serveRecord(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("ETag", `"v1"`)
	http.ServeContent(w, r, "record.txt", modified,
		strings.NewReader(content))
}

// end::record[]

func run(w io.Writer) error {
	// tag::cases[]
	for _, fields := range [][]string{
		{`Accept: */*`},
		{`If-None-Match: "v1"`},
		{`If-Match: "v0"`},
		{`Range: bytes=2-4`},
		{`Range: bytes=20-`},
		{`Range: bytes=2-4`, `If-Range: "v1"`},
		{`Range: bytes=2-4`, `If-Range: "v0"`},
	} {
		r := httptest.NewRequest("GET", "/record", nil)
		for _, field := range fields {
			name, value, _ := strings.Cut(field, ": ")
			r.Header.Set(name, value)
		}
		rec := httptest.NewRecorder()
		serveRecord(rec, r)
		resp := rec.Result()
		fmt.Fprintf(w, "%s\n  %d", strings.Join(fields, ", "),
			resp.StatusCode)
		if v := resp.Header.Get("Content-Range"); v != "" {
			fmt.Fprintf(w, ", Content-Range: %s", v)
		}
		if resp.StatusCode < 300 {
			fmt.Fprintf(w, ", body %s", rec.Body)
		}
		fmt.Fprintln(w)
	}
	// end::cases[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
