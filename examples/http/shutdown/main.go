package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"
)

// tag::serve[]
func serve(ctx context.Context, srv *http.Server,
	ln net.Listener, grace time.Duration) error {
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	ctx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx), grace)
	defer cancel()
	err := srv.Shutdown(ctx)
	if err != nil {
		err = errors.Join(err, srv.Close())
	}
	if e := <-served; !errors.Is(e, http.ErrServerClosed) {
		err = errors.Join(err, e)
	}
	return err
}

// end::serve[]

// tag::new-server[]
func newServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
	}
}

// end::new-server[]

func get(url string) string {
	client := &http.Client{
		Transport: &http.Transport{},
		Timeout:   10 * time.Second,
	}
	defer client.CloseIdleConnections()
	resp, err := client.Get(url)
	if err != nil {
		return "no response"
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 64))
	if err != nil {
		return "incomplete response"
	}
	return fmt.Sprintf("%d %s", resp.StatusCode, b)
}

// tag::stop[]
// stop shuts a server down while its handler is at work.
func stop(w io.Writer, work func(context.Context) bool,
	grace time.Duration) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv := newServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			cancel() // asks the server to stop
			if work(r.Context()) {
				fmt.Fprint(w, "saved")
			}
		}))
	answer := make(chan string, 1)
	go func() { answer <- get("http://" + ln.Addr().String()) }()
	err = serve(ctx, srv, ln, grace)
	fmt.Fprintf(w, "client: %s; serve: %v\n", <-answer, err)
	return nil
}

// end::stop[]

func run(w io.Writer) error {
	// tag::use[]
	quick := func(context.Context) bool {
		time.Sleep(20 * time.Millisecond)
		return true
	}
	stuck := func(ctx context.Context) bool {
		<-ctx.Done()
		return false
	}
	return errors.Join(
		stop(w, quick, 10*time.Second),
		stop(w, stuck, 50*time.Millisecond),
	)
	// end::use[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
