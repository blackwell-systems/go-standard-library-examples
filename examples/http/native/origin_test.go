//go:build go1.27

package native

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOriginAdmission(t *testing.T) {
	var p http.CrossOriginProtection
	calls, denials := 0, 0
	h := p.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(204) }))
	check := func(method, site, origin, path string, want int) {
		t.Helper()
		before := calls
		r := httptest.NewRequest(method, "https://app.example.test"+path, nil)
		if site != "" {
			r.Header.Set("Sec-Fetch-Site", site)
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want || (calls == before+1) != (want == 204) {
			t.Fatalf("%s %s %s %s: %d calls=%d", method, site, origin, path, w.Code, calls-before)
		}
	}
	check("GET", "cross-site", "https://other.test", "/records", 204)
	check("HEAD", "cross-site", "https://other.test", "/records", 204)
	check("OPTIONS", "cross-site", "https://other.test", "/records", 204)
	check("POST", "cross-site", "https://other.test", "/records", 403)
	check("POST", "same-site", "https://other.test", "/records", 403)
	check("POST", "same-origin", "", "/records", 204)
	check("POST", "none", "", "/records", 204)
	check("POST", "", "", "/records", 204)
	check("POST", "", "https://app.example.test", "/records", 204)
	check("POST", "", "http://app.example.test", "/records", 204)
	check("POST", "", "https://app.example.test:444", "/records", 403)
	check("POST", "", "null", "/records", 403)
	if e := p.AddTrustedOrigin("https://trusted.test/path"); e == nil {
		t.Fatal("trusted origin with path accepted")
	}
	if e := p.AddTrustedOrigin("https://trusted.test"); e != nil {
		t.Fatal(e)
	}
	check("POST", "cross-site", "https://trusted.test", "/records", 204)
	check("POST", "cross-site", "https://trusted.test:443", "/records", 403)
	p.AddInsecureBypassPattern("POST /hook/")
	check("POST", "cross-site", "https://other.test", "/hook/", 204)
	check("POST", "cross-site", "https://other.test", "/hook", 403)
	p.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { denials++; w.WriteHeader(418) }))
	r := httptest.NewRequest("POST", "https://app.example.test/records", nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	if e := p.Check(r); e == nil || denials != 0 {
		t.Fatal(e, denials)
	}
	check("POST", "cross-site", "https://other.test", "/records", 418)
	if denials != 1 {
		t.Fatal(denials)
	}
	p.SetDenyHandler(nil)
	check("POST", "cross-site", "https://other.test", "/records", 403)
}
