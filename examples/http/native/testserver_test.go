//go:build go1.27

package native

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestInMemoryServerRouting(t *testing.T) {
	s := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, r.Host) }))
	if s.Listener != nil || s.URL != "" {
		t.Fatal("unexpected prestart state")
	}
	c := s.Client()
	c.Timeout = 3 * time.Second
	if s.Listener != nil {
		t.Fatal("in-memory server has loopback listener")
	}
	// The pinned test client routes this synthetic HTTP authority in memory.
	r, e := c.Get("http://fixture.invalid/records")
	if e != nil {
		t.Fatal(e)
	}
	b, e := io.ReadAll(r.Body)
	r.Body.Close()
	if e != nil || string(b) != "fixture.invalid" {
		t.Fatal(string(b), e)
	}
	empty := httptest.NewTestServer(t, nil)
	ec := empty.Client()
	ec.Timeout = 3 * time.Second
	r, e = ec.Get("http://example.com/")
	if e != nil {
		t.Fatal(e)
	}
	r.Body.Close()
	if r.StatusCode != 500 {
		t.Fatal(r.StatusCode)
	}
}
