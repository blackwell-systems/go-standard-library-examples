//go:build go1.27

package native

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestPinnedCookieCountPolicy(t *testing.T) {
	for _, n := range []int{3000, 3001} {
		p := make([]string, n)
		for i := range p {
			p[i] = "c" + strconv.Itoa(i) + "=v"
		}
		got, e := http.ParseCookie(strings.Join(p, "; "))
		if n == 3000 && (e != nil || len(got) != n) {
			t.Fatal(n, len(got), e)
		}
		if n == 3001 && (e == nil || len(got) != 0) {
			t.Fatal(n, len(got), e)
		}
	}
	t.Setenv("GODEBUG", "httpcookiemaxnum=0")
	got, e := http.ParseCookie(strings.Repeat("a=b; ", 3000) + "a=b")
	if e != nil || len(got) != 3001 {
		t.Fatal(len(got), e)
	}
}

func TestPinnedRangeCountPolicy(t *testing.T) {
	for _, n := range []int{200, 201} {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = fmt.Sprintf("%d-%d", 2*i, 2*i)
		}
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Range", "bytes="+strings.Join(parts, ","))
		w := httptest.NewRecorder()
		http.ServeContent(w, r, "x.txt", time.Time{}, strings.NewReader(strings.Repeat("x", 500)))
		if n == 200 && w.Code != 206 {
			t.Fatal(n, w.Code)
		}
		if n == 201 && (w.Code != 200 || w.Body.Len() != 500) {
			t.Fatal(n, w.Code, w.Body.Len())
		}
	}
}

func TestPinnedHeaderValueCount(t *testing.T) {
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	s.Config.MaxHeaderBytes = 1 << 20
	s.Config.MaxHeaderValueCount = 500
	s.Start()
	defer s.Close()
	c := s.Client()
	c.Timeout = 3 * time.Second
	for _, x := range []struct {
		n        int
		combined bool
		status   int
	}{{497, false, 204}, {498, false, 431}, {600, true, 204}} {
		r, e := http.NewRequest("GET", s.URL, nil)
		if e != nil {
			t.Fatal(e)
		}
		if x.combined {
			r.Header.Set("X-Fixture", strings.Repeat("v,", x.n-1)+"v")
		} else {
			for i := 0; i < x.n; i++ {
				r.Header.Add("X-Fixture", "v")
			}
		}
		res, e := c.Do(r)
		if e != nil {
			t.Fatal(e)
		}
		_, e = io.ReadAll(io.LimitReader(res.Body, 4096))
		res.Body.Close()
		if e != nil || res.StatusCode != x.status {
			t.Fatal(x, res.StatusCode, e)
		}
	}
}
