package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"time"
)

// tag::handler[]
func acknowledge(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	if err := rc.EnableFullDuplex(); err != nil {
		http.Error(w, "streaming not supported",
			http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	lines := bufio.NewScanner(http.MaxBytesReader(w, r.Body, 1<<20))
	for lines.Scan() {
		fmt.Fprintf(w, "ack %q\n", lines.Text())
		if err := rc.Flush(); err != nil {
			return
		}
	}
	if lines.Err() != nil {
		panic(http.ErrAbortHandler)
	}
}

// end::handler[]

// tag::produce[]
func produce(ctx context.Context, w io.Writer, records []string,
	acked <-chan struct{}) error {
	for _, s := range records {
		if _, err := fmt.Fprintln(w, s); err != nil {
			return err
		}
		select {
		case <-acked:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

// end::produce[]

// tag::exchange[]
func exchange(ctx context.Context, w io.Writer, c *http.Client,
	url string, records []string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	pr, pw := io.Pipe()
	defer pr.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		url, pr)
	if err != nil {
		return err
	}
	acked := make(chan struct{}, len(records))
	produced := make(chan error, 1)
	go func() {
		err := produce(ctx, pw, records, acked)
		pw.CloseWithError(err)
		produced <- err
	}()
	err = receive(w, c, req, acked)
	cancel()
	pr.Close()
	return errors.Join(err, <-produced)
}

// end::exchange[]

func receive(w io.Writer, c *http.Client, req *http.Request,
	acked chan<- struct{}) error {
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	lines := bufio.NewScanner(io.LimitReader(resp.Body, 1<<20))
	for lines.Scan() {
		fmt.Fprintln(w, lines.Text())
		select {
		case acked <- struct{}{}:
		default:
			return errors.New("more answers than records")
		}
	}
	return lines.Err()
}

func run(w io.Writer) error {
	srv := httptest.NewServer(http.HandlerFunc(acknowledge))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return exchange(ctx, w, srv.Client(), srv.URL,
		[]string{"oak", "elm"})
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
