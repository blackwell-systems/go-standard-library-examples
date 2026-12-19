package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAdmissionBeforeCommit(t *testing.T) {
	s := newStore()
	h := s.handler(func(r *http.Request) bool { return r.Header.Get("X-Fixture-Allow") == "yes" })
	for _, x := range []struct {
		path, body string
		allow      bool
		status     int
	}{
		{"/records/a", `{"name":"oak"}`, false, 401},
		{"/records/a", `{"name":"` + strings.Repeat("x", 65) + `"}`, true, 413},
		{"/records/a", `{"name":"oak"} {}`, true, 400},
		{"/records/a%2Fb", `{"name":"oak"}`, true, 400},
		{"/records/a%FF", `{"name":"oak"}`, true, 400},
		{"/records/" + strings.Repeat("a", 65), `{"name":"oak"}`, true, 400},
	} {
		r := httptest.NewRequest("POST", x.path, strings.NewReader(x.body))
		if x.allow {
			r.Header.Set("X-Fixture-Allow", "yes")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != x.status || s.count() != 0 {
			t.Fatalf("status=%d count=%d", w.Code, s.count())
		}
	}
}

func TestConcurrentIdenticalAndConflictingOperations(t *testing.T) {
	s := newStore()
	h := s.handler(func(*http.Request) bool { return true })
	const n = 12
	results := make(chan int, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", "/records/a", strings.NewReader(`{"name":"oak"}`)))
			results <- w.Code
		}()
	}
	wg.Wait()
	close(results)
	created, existing := 0, 0
	for code := range results {
		switch code {
		case 201:
			created++
		case 200:
			existing++
		default:
			t.Fatal(code)
		}
	}
	if created != 1 || existing != n-1 || s.count() != 1 {
		t.Fatal(created, existing, s.count())
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/records/a", strings.NewReader(`{"name":"ash"}`)))
	if w.Code != 409 || s.count() != 1 {
		t.Fatal(w.Code, s.count())
	}
}

type roundFunc func(*http.Request) (*http.Response, error)

func (f roundFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestUnknownOutcomeAndExplicitReconciliation(t *testing.T) {
	s := newStore()
	h := s.handler(func(*http.Request) bool { return true })
	srv := httptest.NewServer(h)
	defer srv.Close()
	good := srv.Client()
	good.Timeout = 3 * time.Second
	lost := errors.New("synthetic lost response")
	c := &http.Client{Timeout: 3 * time.Second, Transport: roundFunc(func(r *http.Request) (*http.Response, error) {
		res, e := good.Transport.RoundTrip(r)
		if e != nil {
			return nil, e
		}
		defer res.Body.Close()
		if _, e = io.Copy(io.Discard, res.Body); e != nil {
			return nil, e
		}
		return nil, lost
	})}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	result, e := service{client: c, base: srv.URL}.submit(ctx, "a", Record{"oak"})
	if !errors.Is(e, lost) || result != (Receipt{}) || s.count() != 1 {
		t.Fatal(result, e, s.count())
	}
	result, e = service{client: good, base: srv.URL}.submit(ctx, "a", Record{"oak"})
	if e != nil || result != (Receipt{"a", "oak"}) || s.count() != 1 {
		t.Fatal(result, e, s.count())
	}
	_, e = service{client: good, base: srv.URL}.submit(ctx, "a", Record{"ash"})
	var status StatusError
	if !errors.As(e, &status) || status != 409 {
		t.Fatal(e)
	}
}

func TestResponseAdmission(t *testing.T) {
	for _, x := range []struct {
		body string
		want error
	}{
		{`{"id":"wrong","name":"oak"}`, ErrReceipt},
		{strings.Repeat("x", maxReceipt+1), ErrResponseLimit},
	} {
		t.Run(fmt.Sprint(x.want), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, x.body) }))
			defer srv.Close()
			c := srv.Client()
			c.Timeout = 3 * time.Second
			v, e := service{client: c, base: srv.URL}.submit(context.Background(), "a", Record{"oak"})
			if !errors.Is(e, x.want) || v != (Receipt{}) {
				t.Fatal(v, e)
			}
		})
	}
}

func TestLargestReceiptFits(t *testing.T) {
	id := strings.Repeat("a", 64)
	for _, c := range []string{"<", "\u2028", "\xff"} {
		name := strings.Repeat(c, (maxBody-len(`{"name":""}`))/len(c))
		body := `{"name":"` + name + `"}`
		s := newStore()
		h := s.handler(func(*http.Request) bool { return true })
		for _, want := range []int{201, 200} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", "/records/"+id, strings.NewReader(body)))
			if w.Code != want {
				t.Fatalf("%q: status %d, want %d", c, w.Code, want)
			}
			if c == "<" && len(body) != maxBody {
				t.Fatalf("body of %d bytes", len(body))
			}
			t.Logf("%q: receipt of %d bytes", c, w.Body.Len())
			if _, err := readReceipt(w.Body, id, s.records[id]); err != nil {
				t.Fatalf("%q: %v", c, err)
			}
		}
	}
}

func TestInvalidInputIsNotSent(t *testing.T) {
	c := &http.Client{Transport: roundFunc(func(*http.Request) (*http.Response, error) {
		t.Error("request sent")
		return nil, errors.New("unexpected request")
	})}
	for _, x := range []struct{ id, name string }{
		{"", "oak"}, {"a/b", "oak"}, {strings.Repeat("a", 65), "oak"}, {"a", "\xff"},
	} {
		_, err := service{client: c, base: "http://example.com"}.submit(context.Background(), x.id, Record{x.name})
		if !errors.Is(err, ErrInput) {
			t.Errorf("%q %q: %v", x.id, x.name, err)
		}
	}
}
