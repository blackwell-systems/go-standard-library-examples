//go:build go1.27

package native

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestExplicitConnectionReservation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, r.RemoteAddr) }))
	defer srv.Close()
	// Explicit connections must not share a limited transport on Go 1.27.4.
	tr := &http.Transport{}
	defer tr.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cc, e := tr.NewClientConn(ctx, "http", srv.Listener.Addr().String())
	if e != nil {
		t.Fatal(e)
	}
	defer cc.Close()
	state := make(chan struct{}, 1)
	cc.SetStateHook(func(*http.ClientConn) {
		select {
		case state <- struct{}{}:
		default:
		}
	})
	defer cc.SetStateHook(nil)
	if cc.Available() != 1 || cc.InFlight() != 0 || cc.Err() != nil {
		t.Fatal("initial state")
	}
	if e = cc.Reserve(); e != nil {
		t.Fatal(e)
	}
	if cc.Available() != 0 || cc.InFlight() != 1 {
		t.Fatal("reserved state")
	}
	if e = cc.Reserve(); e == nil {
		t.Fatal("over-reservation")
	}
	cc.Release()
	if cc.Available() != 1 || cc.InFlight() != 0 {
		t.Fatal("released state")
	}
	if e = cc.Reserve(); e != nil {
		t.Fatal(e)
	}
	req, e := http.NewRequestWithContext(ctx, "GET", srv.URL, nil)
	if e != nil {
		cc.Release()
		t.Fatal(e)
	}
	res, e := cc.RoundTrip(req)
	if e != nil {
		t.Fatal(e)
	}
	b, e := io.ReadAll(res.Body)
	res.Body.Close()
	if e != nil {
		t.Fatal(e)
	}
	for cc.Available() != 1 || cc.InFlight() != 0 {
		select {
		case <-state:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	// A normal pooled exchange is independent of the caller-owned connection.
	c := &http.Client{Transport: tr, Timeout: 3 * time.Second}
	res, e = c.Get(srv.URL)
	if e != nil {
		t.Fatal(e)
	}
	pooled, e := io.ReadAll(res.Body)
	res.Body.Close()
	if e != nil || string(pooled) == string(b) {
		t.Fatal("pool reused explicit connection", e)
	}
	tr.CloseIdleConnections()
	if cc.Err() != nil {
		t.Fatal(cc.Err())
	}
	if e = cc.Close(); e != nil {
		t.Fatal(e)
	}
	if cc.Available() != 0 || cc.InFlight() != 0 || cc.Err() == nil {
		t.Fatal("closed state")
	}
	if e = cc.Reserve(); e == nil {
		t.Fatal("reserve after close")
	}
}
