package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"
)

func compress(s string) ([]byte, error) {
	var b bytes.Buffer
	zw := gzip.NewWriter(&b)
	if _, err := io.WriteString(zw, s); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func handlers() (http.Handler, error) {
	record, err := compress(`{"name":"oak"}`)
	if err != nil {
		return nil, err
	}
	large, err := compress(strings.Repeat("x", 100_000))
	if err != nil {
		return nil, err
	}
	m := http.NewServeMux()
	for pattern, b := range map[string][]byte{
		"GET /record":    record,
		"GET /large":     large,
		"GET /truncated": record[:len(record)-8],
	} {
		m.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Content-Encoding", "gzip")
			_, _ = w.Write(b)
		})
	}
	return m, nil
}

// tag::fetch[]
func fetch(ctx context.Context, c *http.Client,
	url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept-Encoding", "gzip")
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	return Admit(resp, 4<<10, 64<<10)
}

// end::fetch[]

func run(w io.Writer) error {
	h, err := handlers()
	if err != nil {
		return err
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	ctx := context.Background()
	// tag::paths[]
	for _, path := range []string{
		"/record", "/large", "/truncated", "/absent",
	} {
		b, err := fetch(ctx, srv.Client(), srv.URL+path)
		fmt.Fprintf(w, "%s: %d bytes, %v\n", path, len(b), err)
	}
	// end::paths[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
