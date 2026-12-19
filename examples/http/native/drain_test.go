//go:build go1.27

package native

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestPinnedEarlyCloseDrain(t *testing.T) {
	for _, x := range []struct {
		name                  string
		size, read            int
		held, chunked, reused bool
	}{
		{"small", 64, 1, false, false, true},
		{"large-declared-small-remainder", (256 << 10) + 1, 256 << 10, false, false, false},
		{"large-chunked", (256 << 10) + 2, 1, false, true, false},
		{"held", 64, 1, true, false, false},
	} {
		t.Run(x.name, func(t *testing.T) {
			release := make(chan struct{})
			var released atomic.Bool
			done := make(chan struct{})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/first" {
					io.WriteString(w, "ok")
					return
				}
				defer close(done)
				if !x.chunked {
					w.Header().Set("Content-Length", strconv.Itoa(x.size))
				}
				if x.held {
					io.WriteString(w, "x")
					http.NewResponseController(w).Flush()
					<-release
					io.WriteString(w, strings.Repeat("x", x.size-1))
					return
				}
				if x.chunked {
					http.NewResponseController(w).Flush()
				}
				io.WriteString(w, strings.Repeat("x", x.size))
			}))
			defer srv.Close()
			defer func() {
				if released.CompareAndSwap(false, true) {
					close(release)
				}
			}()
			tr := &http.Transport{MaxConnsPerHost: 1}
			defer tr.CloseIdleConnections()
			c := &http.Client{Transport: tr, Timeout: 5 * time.Second}
			res, e := c.Get(srv.URL + "/first")
			if e != nil {
				t.Fatal(e)
			}
			if x.chunked && res.ContentLength != -1 {
				res.Body.Close()
				t.Fatal(res.ContentLength)
			}
			if _, e = io.CopyN(io.Discard, res.Body, int64(x.read)); e != nil {
				res.Body.Close()
				t.Fatal(e)
			}
			if e = res.Body.Close(); e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			var reused atomic.Bool
			ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{GotConn: func(i httptrace.GotConnInfo) { reused.Store(i.Reused) }})
			req, e := http.NewRequestWithContext(ctx, "GET", srv.URL+"/second", nil)
			if e != nil {
				t.Fatal(e)
			}
			res, e = c.Do(req)
			if e != nil {
				t.Fatal(e)
			}
			b, e := io.ReadAll(res.Body)
			res.Body.Close()
			if e != nil || string(b) != "ok" || reused.Load() != x.reused {
				t.Fatal(string(b), e, reused.Load())
			}
			if released.CompareAndSwap(false, true) {
				close(release)
			}
			select {
			case <-done:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		})
	}
}
