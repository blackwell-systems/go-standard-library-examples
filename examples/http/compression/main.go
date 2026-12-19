package main

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"
)

func record(w http.ResponseWriter, r *http.Request) {
	text := strings.Repeat("oak ", 250)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if r.Header.Get("Accept-Encoding") != "gzip" {
		_, _ = io.WriteString(w, text)
		return
	}
	w.Header().Set("Content-Encoding", "gzip")
	zw := gzip.NewWriter(w)
	_, _ = io.WriteString(zw, text)
	_ = zw.Close()
}

// tag::receive[]
func receive(w io.Writer, url, accept string, disable bool) error {
	tr := &http.Transport{DisableCompression: disable}
	defer tr.CloseIdleConnections()
	c := &http.Client{Transport: tr, Timeout: 5 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if accept != "" {
		req.Header.Set("Accept-Encoding", accept)
	}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<10))
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "uncompressed=%t encoding=%q text=%t\n",
		resp.Uncompressed, resp.Header.Get("Content-Encoding"),
		strings.HasPrefix(string(b), "oak "))
	return nil
}

// end::receive[]

func run(w io.Writer) error {
	srv := httptest.NewServer(http.HandlerFunc(record))
	defer srv.Close()
	// tag::requests[]
	return errors.Join(
		receive(w, srv.URL, "", false),
		receive(w, srv.URL, "gzip", false),
		receive(w, srv.URL, "", true),
	)
	// end::requests[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
