package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"time"
)

const terminal = "X-Stream-Complete"

var (
	errBudget     = errors.New("body exceeds the budget")
	errIncomplete = errors.New("no completion marker")
)

// tag::stream-handler[]
func stream(w http.ResponseWriter, r *http.Request,
	release <-chan struct{}) error {
	w.Header().Set("Trailer", terminal)
	w.WriteHeader(http.StatusOK)
	if _, err := io.WriteString(w, "oak\n"); err != nil {
		return err
	}
	if err := http.NewResponseController(w).Flush(); err != nil {
		return err
	}
	select {
	case <-release:
	case <-r.Context().Done():
		return r.Context().Err()
	}
	if _, err := io.WriteString(w, "ash\n"); err != nil {
		return err
	}
	w.Header().Set(terminal, "yes")
	return nil
}

// end::stream-handler[]

// tag::terminal-check[]
func finish(resp *http.Response, limit int64) ([]byte, error) {
	if limit < 0 || limit > 1024 {
		return nil, errBudget
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errBudget
	}
	if resp.Trailer.Get(terminal) != "yes" {
		return nil, errIncomplete
	}
	return data, nil
}

// end::terminal-check[]

func get(h http.HandlerFunc, use func(*http.Response) error) error {
	server := httptest.NewServer(h)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", server.URL, nil)
	if err != nil {
		return err
	}
	resp, err := server.Client().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return use(resp)
}

func run(w io.Writer) error {
	release := make(chan struct{})
	handler := func(rw http.ResponseWriter, r *http.Request) {
		if err := stream(rw, r, release); err != nil {
			panic(http.ErrAbortHandler)
		}
	}
	return get(handler, func(resp *http.Response) error {
		// tag::read-prefix[]
		first := make([]byte, 4)
		if _, err := io.ReadFull(resp.Body, first); err != nil {
			return err
		}
		fmt.Fprintf(w, "%d %q marker=%q\n", resp.StatusCode,
			first, resp.Trailer.Get(terminal))

		close(release)
		rest, err := finish(resp, 4)
		fmt.Fprintf(w, "%q marker=%q %v\n",
			rest, resp.Trailer.Get(terminal), err)
		// end::read-prefix[]
		return nil
	})
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
