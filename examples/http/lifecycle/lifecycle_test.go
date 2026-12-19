package lifecycle

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestShutdownDoesNotJoinServe(t *testing.T) {
	ln, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-release
		_, _ = io.WriteString(w, "done")
	})}
	defer srv.Close()
	released := false
	defer func() {
		if !released {
			close(release)
		}
	}()
	serve := make(chan error, 1)
	go func() { serve <- srv.Serve(ln) }()
	client := &http.Client{Timeout: 4 * time.Second}
	defer client.CloseIdleConnections()
	result := make(chan error, 1)
	go func() {
		res, e := client.Get("http://" + ln.Addr().String())
		if e == nil {
			var b []byte
			b, e = io.ReadAll(res.Body)
			res.Body.Close()
			if e == nil && string(b) != "done" {
				e = errors.New("bad body")
			}
		}
		result <- e
	}()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("handler not entered")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	shut := make(chan error, 1)
	go func() { shut <- srv.Shutdown(ctx) }()
	select {
	case e = <-serve:
		if !errors.Is(e, http.ErrServerClosed) {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	select {
	case e = <-shut:
		t.Fatalf("shutdown returned with active handler: %v", e)
	default:
	}
	close(release)
	released = true
	select {
	case e = <-result:
		if e != nil {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	select {
	case e = <-shut:
		if e != nil {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}
