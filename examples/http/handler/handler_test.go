package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newHandler() http.Handler {
	return readOnly(&catalog{names: map[string]string{"7": "oak"}})
}

// tag::recorder[]
func TestCatalog(t *testing.T) {
	for _, tc := range []struct {
		method, target string
		status         int
		body           string
	}{
		{"GET", "/?id=7", 200, "oak\n"},
		{"GET", "/?id=8", 404, "no such record\n"},
		{"DELETE", "/?id=7", 405, "read only\n"},
	} {
		t.Run(tc.method+" "+tc.target, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.target, nil)
			rec := httptest.NewRecorder()
			newHandler().ServeHTTP(rec, r)
			if got := rec.Result().StatusCode; got != tc.status {
				t.Errorf("status %d, want %d", got, tc.status)
			}
			if got := rec.Body.String(); got != tc.body {
				t.Errorf("body %q, want %q", got, tc.body)
			}
		})
	}
}

// end::recorder[]

// tag::server[]
func TestHeadHasNoBody(t *testing.T) {
	rec := httptest.NewRecorder()
	newHandler().ServeHTTP(rec,
		httptest.NewRequest("HEAD", "/?id=7", nil))
	t.Logf("recorder: %d bytes", rec.Body.Len())

	srv := httptest.NewTestServer(t, newHandler())
	resp, err := srv.Client().Head("http://records.example.com/?id=7")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil || len(b) != 0 || resp.StatusCode != 200 {
		t.Fatalf("status %d, body %q, error %v",
			resp.StatusCode, b, err)
	}
	t.Logf("client: %d bytes, length %d", len(b), resp.ContentLength)
}

// end::server[]
