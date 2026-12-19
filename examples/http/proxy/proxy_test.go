package proxy

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"testing"
)

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("synthetic transport failure")
}

func TestRewriteHeaderProvenance(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "host=%s\nforwarded=%s\nxff=%s\nproto=%s\nhop=%s\ntrusted=%s\n", r.Host, r.Header.Get("Forwarded"), r.Header.Get("X-Forwarded-For"), r.Header.Get("X-Forwarded-Proto"), r.Header.Get("X-Hop"), r.Header.Get("X-Trusted"))
	}))
	defer backend.Close()
	target, err := url.Parse(backend.URL)
	if err != nil {
		t.Fatal(err)
	}
	tr := &http.Transport{}
	defer tr.CloseIdleConnections()
	p := &httputil.ReverseProxy{Transport: tr,
		// tag::rewrite[]
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.SetXForwarded()
			r.Out.Header.Set("X-Trusted", "edge")
		},
		// end::rewrite[]
	}
	req := httptest.NewRequest("GET", "http://synthetic.invalid/record", nil)
	req.RemoteAddr = "192.0.2.10:1234"
	req.Header.Set("Forwarded", "for=untrusted")
	req.Header.Set("X-Forwarded-For", "untrusted")
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("Connection", "X-Hop, X-Trusted")
	req.Header.Set("X-Hop", "untrusted")
	req.Header.Set("X-Trusted", "untrusted")
	rr := httptest.NewRecorder()
	p.ServeHTTP(rr, req)
	want := fmt.Sprintf("host=%s\nforwarded=\nxff=192.0.2.10\nproto=http\nhop=\ntrusted=edge\n", target.Host)
	if rr.Code != 200 || rr.Body.String() != want {
		t.Fatalf("status=%d body=%q", rr.Code, rr.Body.String())
	}
	if req.Header.Get("X-Forwarded-For") != "untrusted" {
		t.Fatal("incoming header mutated")
	}
}

func TestProxyFailureBoundaries(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503); fmt.Fprint(w, "unavailable") }))
	defer backend.Close()
	target, err := url.Parse(backend.URL)
	if err != nil {
		t.Fatal(err)
	}
	tr := &http.Transport{}
	defer tr.CloseIdleConnections()
	for _, mode := range []string{"status", "transport", "modify"} {
		t.Run(mode, func(t *testing.T) {
			calls := 0
			p := &httputil.ReverseProxy{Transport: tr, Rewrite: func(r *httputil.ProxyRequest) { r.SetURL(target) }, ErrorHandler: func(w http.ResponseWriter, r *http.Request, e error) { calls++; http.Error(w, "upstream failure", 502) }}
			if mode == "transport" {
				p.Transport = failingTransport{}
			}
			if mode == "modify" {
				p.ModifyResponse = func(r *http.Response) error { return errors.New("synthetic response rejection") }
			}
			rr := httptest.NewRecorder()
			p.ServeHTTP(rr, httptest.NewRequest("GET", "http://synthetic.invalid/record", nil))
			res := rr.Result()
			defer res.Body.Close()
			b, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "status" {
				if res.StatusCode != 503 || calls != 0 || string(b) != "unavailable" {
					t.Fatalf("status %d calls %d body %q", res.StatusCode, calls, b)
				}
			} else if res.StatusCode != 502 || calls != 1 || strings.TrimSpace(string(b)) != "upstream failure" {
				t.Fatalf("status %d calls %d body %q", res.StatusCode, calls, b)
			}
		})
	}
}
