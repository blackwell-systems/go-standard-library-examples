package protocol

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMultiplexAndCancelOneStream(t *testing.T) {
	const bound = 5 * time.Second
	entered := make(chan struct{})
	stopped := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/hold" {
			w.WriteHeader(200)
			fmt.Fprint(w, "prefix")
			w.(http.Flusher).Flush()
			close(entered)
			select {
			case <-r.Context().Done():
			case <-release:
			}
			close(stopped)
			return
		}
		fmt.Fprint(w, "other")
	}))
	s.EnableHTTP2 = true
	s.StartTLS()
	defer s.Close()
	defer unblock()
	c := s.Client()
	c.Timeout = bound
	c.Transport.(*http.Transport).MaxConnsPerHost = 1
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", s.URL+"/hold", nil)
	if err != nil {
		t.Fatal(err)
	}
	first, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Body.Close()
	if first.ProtoMajor != 2 || first.TLS == nil || first.TLS.NegotiatedProtocol != "h2" {
		t.Fatalf("protocol: %s TLS=%v", first.Proto, first.TLS)
	}
	select {
	case <-entered:
	case <-time.After(bound):
		t.Fatal("no active stream")
	}
	prefix := make([]byte, len("prefix"))
	if _, err := io.ReadFull(first.Body, prefix); err != nil || string(prefix) != "prefix" {
		t.Fatalf("prefix %q %v", prefix, err)
	}
	var reused atomic.Bool
	trace := &httptrace.ClientTrace{GotConn: func(i httptrace.GotConnInfo) { reused.Store(i.Reused) }}
	secondReq, err := http.NewRequestWithContext(httptrace.WithClientTrace(context.Background(), trace), "GET", s.URL+"/other", nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := c.Do(secondReq)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(second.Body)
	second.Body.Close()
	if err != nil || string(b) != "other" || second.ProtoMajor != 2 || !reused.Load() {
		t.Fatalf("second: %q %v %s reused=%v", b, err, second.Proto, reused.Load())
	}
	cancel()
	if _, err := io.ReadAll(first.Body); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel read: %v", err)
	}
	select {
	case <-stopped:
	case <-time.After(bound):
		t.Fatal("handler did not observe cancellation")
	}
	third, err := c.Get(s.URL + "/other")
	if err != nil {
		t.Fatal(err)
	}
	defer third.Body.Close()
	b, err = io.ReadAll(third.Body)
	if err != nil || string(b) != "other" || third.ProtoMajor != 2 {
		t.Fatalf("third: %q %v %s", b, err, third.Proto)
	}
}
