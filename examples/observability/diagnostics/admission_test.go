package diagnostics

import (
	"net/http"
	"net/http/httptest"
	httppprof "net/http/pprof"
	"net/url"
	"strconv"
	"testing"
)

// tag::diagnostic-admission[]
func admit(next http.Handler) http.Handler {
	serve := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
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

func TestAdmission(t *testing.T) {
	calls := 0
	handler := admit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tc := range []struct {
		method, query string
		status        int
	}{
		{"GET", "seconds=1", 204}, {"GET", "seconds=2", 204},
		{"GET", "", 400}, {"GET", "seconds=0", 400},
		{"GET", "seconds=3", 400}, {"GET", "seconds=NaN", 400},
		{"GET", "seconds=1&seconds=2", 400},
		{"GET", "seconds=1&gc=1", 400}, {"GET", "seconds=%ZZ", 400},
		{"POST", "seconds=1", 405},
	} {
		r := httptest.NewRequest(tc.method, "/debug?"+tc.query, nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("%s %s: %d", tc.method, tc.query, w.Code)
		}
	}
	if calls != 2 {
		t.Fatalf("admitted: %d", calls)
	}
}

// tag::diagnostic-mux[]
func TestDiagnosticMux(t *testing.T) {
	mux := http.NewServeMux()
	missing := httppprof.Handler("book-no-such-profile")
	mux.Handle("GET /diagnostic/missing", missing)
	cpu := http.HandlerFunc(httppprof.Profile)
	mux.Handle("GET /diagnostic/cpu", admit(cpu))
	for _, tc := range []struct {
		path   string
		status int
	}{
		{"/diagnostic/missing", 404},
		{"/diagnostic/cpu?seconds=0", 400},
		{"/debug/pprof/", 404},
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status {
			t.Fatalf("%s: %d", tc.path, w.Code)
		}
	}
}

// end::diagnostic-mux[]
