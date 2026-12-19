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
	// tag::endings[]
	unmarked := func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "oak\n")
	}
	short := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "8")
		io.WriteString(w, "oak\n")
	}
	marked := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Trailer", terminal)
		io.WriteString(w, "oak\n")
		w.Header().Set(terminal, "yes")
	}
	// end::endings[]
	for _, c := range []struct {
		name    string
		handler http.HandlerFunc
		limit   int64
	}{
		{"unmarked", unmarked, 8}, {"short", short, 8},
		{"marked, limit 3", marked, 3}, {"marked, limit 4", marked, 4},
	} {
		err := get(c.handler, func(resp *http.Response) error {
			data, err := finish(resp, c.limit)
			fmt.Fprintf(w, "%s: %d %q %v\n",
				c.name, resp.StatusCode, data, err)
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
