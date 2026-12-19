package retry

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetryAfterWrittenRequest(t *testing.T) {
	for _, tc := range []struct {
		name, method string
		key          []string
		retry        bool
	}{
		{"get", "GET", nil, true},
		{"post", "POST", nil, false},
		{"post-key", "POST", []string{"fixture"}, true},
		{"post-empty-key", "POST", []string{}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/warm" {
					fmt.Fprint(w, "warm")
					return
				}
				p, e := io.ReadAll(io.LimitReader(r.Body, 16))
				if e != nil || (tc.method == "POST" && string(p) != "oak") || (tc.method == "GET" && len(p) != 0) {
					t.Errorf("request body %q: %v", p, e)
				}
				if got := r.Header.Get("Idempotency-Key"); got != strings.Join(tc.key, "") {
					t.Errorf("key %q", got)
				}
				if calls.Add(1) == 1 {
					c, _, e := http.NewResponseController(w).Hijack()
					if e != nil {
						t.Error(e)
						return
					}
					c.Close()
					return
				}
				fmt.Fprint(w, "receipt")
			}))
			defer s.Close()
			tr := &http.Transport{MaxConnsPerHost: 1}
			defer tr.CloseIdleConnections()
			c := &http.Client{Transport: tr, Timeout: 3 * time.Second}
			warm, e := c.Get(s.URL + "/warm")
			if e != nil {
				t.Fatal(e)
			}
			_, e = io.ReadAll(io.LimitReader(warm.Body, 16))
			warm.Body.Close()
			if e != nil {
				t.Fatal(e)
			}
			var body io.Reader
			if tc.method == "POST" {
				body = strings.NewReader("oak")
			}
			r, e := http.NewRequest(tc.method, s.URL+"/operation", body)
			if e != nil {
				t.Fatal(e)
			}
			if tc.key != nil {
				r.Header["Idempotency-Key"] = tc.key
			}
			var reused atomic.Bool
			r = r.WithContext(httptrace.WithClientTrace(r.Context(), &httptrace.ClientTrace{GotConn: func(i httptrace.GotConnInfo) {
				if i.Reused {
					reused.Store(true)
				}
			}}))
			res, e := c.Do(r)
			if !tc.retry {
				if res != nil {
					res.Body.Close()
				}
				if e == nil || calls.Load() != 1 {
					t.Fatal("unexpected retry", e, calls.Load())
				}
			} else {
				if e != nil {
					t.Fatal(e)
				}
				p, e := io.ReadAll(io.LimitReader(res.Body, 16))
				res.Body.Close()
				if e != nil || string(p) != "receipt" || calls.Load() != 2 {
					t.Fatal(string(p), e, calls.Load())
				}
			}
			if !reused.Load() {
				t.Fatal("first operation must use a previously used connection")
			}
		})
	}
}
