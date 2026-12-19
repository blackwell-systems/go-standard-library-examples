package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"time"
)

func show(w io.Writer, label string, cc *http.ClientConn) {
	fmt.Fprintf(w, "%-9s available=%d in flight=%d\n", label,
		cc.Available(), cc.InFlight())
}

func run(w io.Writer) error {
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, "record")
		}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tr := &http.Transport{}
	defer tr.CloseIdleConnections()

	// tag::connect[]
	cc, err := tr.NewClientConn(ctx, "http",
		srv.Listener.Addr().String())
	if err != nil {
		return err
	}
	defer cc.Close()
	changed := make(chan struct{}, 1)
	cc.SetStateHook(func(*http.ClientConn) {
		select {
		case changed <- struct{}{}:
		default:
		}
	})
	show(w, "new", cc)
	// end::connect[]

	// tag::reserve[]
	if err := cc.Reserve(); err != nil {
		return err
	}
	show(w, "reserved", cc)
	fmt.Fprintln(w, "second reservation:", cc.Reserve())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		srv.URL, nil)
	if err != nil {
		cc.Release()
		return err
	}
	resp, err := cc.RoundTrip(req)
	if err != nil {
		return err
	}
	show(w, "response", cc)
	resp.Body.Close()
	// end::reserve[]

	// tag::wait[]
	for cc.Available() == 0 && cc.Err() == nil {
		select {
		case <-changed:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	show(w, "idle", cc)
	// end::wait[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
