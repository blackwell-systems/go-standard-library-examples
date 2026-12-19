//go:build go1.27

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPinnedRedirectStatus(t *testing.T) {
	m := http.NewServeMux()
	m.HandleFunc("POST /records/", func(http.ResponseWriter, *http.Request) {})
	w := httptest.NewRecorder()
	m.ServeHTTP(w, httptest.NewRequest("POST", "/records?q=1", strings.NewReader("oak")))
	if w.Code != http.StatusTemporaryRedirect || w.Header().Get("Location") != "/records/?q=1" {
		t.Fatal(w.Code, w.Header())
	}
}
