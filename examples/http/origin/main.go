package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
)

// tag::protect[]
func protect(next http.Handler) (http.Handler, error) {
	p := http.NewCrossOriginProtection()
	err := p.AddTrustedOrigin("https://admin.example.com")
	if err != nil {
		return nil, err
	}
	return p.Handler(next), nil
}

// end::protect[]

func run(w io.Writer) error {
	save := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}
	h, err := protect(http.HandlerFunc(save))
	if err != nil {
		return err
	}
	// tag::cases[]
	for _, x := range []struct{ method, site, origin string }{
		{"POST", "same-origin", "https://app.example.com"},
		{"POST", "cross-site", "https://evil.example.net"},
		{"POST", "same-site", "https://blog.example.com"},
		{"POST", "same-site", "https://admin.example.com"},
		{"POST", "", "https://evil.example.net"},
		{"POST", "", ""},
		{"GET", "cross-site", "https://evil.example.net"},
	} {
		r := httptest.NewRequest(x.method,
			"https://app.example.com/records", nil)
		if x.site != "" {
			r.Header.Set("Sec-Fetch-Site", x.site)
		}
		if x.origin != "" {
			r.Header.Set("Origin", x.origin)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		fmt.Fprintf(w, "%-4s %-11s %-25s %d\n",
			x.method, x.site, x.origin, rec.Code)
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
