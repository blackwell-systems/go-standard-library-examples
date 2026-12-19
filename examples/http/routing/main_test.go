package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSpecificityAndSegments(t *testing.T) {
	m := routes()
	for _, x := range []struct {
		method, path, body, pattern string
		status                      int
	}{
		{"GET", "/records/oak%2Fleaf", "oak/leaf", "GET /records/{id}", 200},
		{"GET", "/records/latest", "latest record", "GET /records/latest", 200},
		{"GET", "/records/oak/leaf", "", "", 404},
		{"POST", "/records/oak", "", "", 405},
		{"HEAD", "/records/oak", "oak", "GET /records/{id}", 200},
	} {
		r := httptest.NewRequest(x.method, x.path, nil)
		w := httptest.NewRecorder()
		_, p := m.Handler(r)
		if r.PathValue("id") != "" || p != x.pattern {
			t.Fatalf("Handler lookup %s: %q", x.path, p)
		}
		m.ServeHTTP(w, r)
		if w.Code != x.status {
			t.Fatalf("%s: %d", x.path, w.Code)
		}
		if x.status == 200 && (w.Body.String() != x.body || r.Pattern != x.pattern) {
			t.Fatalf("%s: %q %q", x.path, w.Body, r.Pattern)
		}
		if x.status == 405 && w.Header().Get("Allow") != "GET, HEAD" {
			t.Fatal(w.Header())
		}
	}
}
func TestHostExceptionAndExactRoot(t *testing.T) {
	m := http.NewServeMux()
	m.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "general") })
	m.HandleFunc("fixture.test/records/{rest...}", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, r.PathValue("rest")) })
	for _, x := range []struct{ url, want string }{{"http://fixture.test/records/a/b", "a/b"}, {"http://other.test/records/a/b", "general"}} {
		w := httptest.NewRecorder()
		m.ServeHTTP(w, httptest.NewRequest("GET", x.url, nil))
		if w.Body.String() != x.want {
			t.Fatal(w.Body)
		}
	}
	root := http.NewServeMux()
	root.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "root") })
	for _, x := range []struct {
		path string
		code int
	}{{"/", 200}, {"/else", 404}} {
		w := httptest.NewRecorder()
		root.ServeHTTP(w, httptest.NewRequest("GET", x.path, nil))
		if w.Code != x.code {
			t.Fatal(w.Code)
		}
	}
}
func TestConflict(t *testing.T) {
	m := http.NewServeMux()
	m.HandleFunc("GET /", func(http.ResponseWriter, *http.Request) {})
	defer func() {
		if recover() == nil {
			t.Error("overlapping incomparable patterns accepted")
		}
	}()
	m.HandleFunc("/index.html", func(http.ResponseWriter, *http.Request) {})
}
func TestPathValue(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.SetPathValue("id", "private")
	if r.PathValue("id") != "private" || r.PathValue("missing") != "" {
		t.Fatal("path value")
	}
}
func TestRedirectLocation(t *testing.T) {
	m := http.NewServeMux()
	m.HandleFunc("POST /records/", func(http.ResponseWriter, *http.Request) {})
	w := httptest.NewRecorder()
	m.ServeHTTP(w, httptest.NewRequest("POST", "/records?q=1", strings.NewReader("oak")))
	if w.Code/100 != 3 || w.Header().Get("Location") != "/records/?q=1" {
		t.Fatal(w.Code, w.Header())
	}
}
