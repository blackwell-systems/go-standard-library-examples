package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"
)

func handlers() http.Handler {
	m := http.NewServeMux()
	for pattern, code := range map[string]int{
		"/found": http.StatusFound,
		"/moved": http.StatusPermanentRedirect,
	} {
		m.Handle(pattern, http.RedirectHandler("/end", code))
	}
	m.Handle("/away", http.RedirectHandler(
		"http://files.example.com/end", http.StatusFound))
	m.HandleFunc("/end", report)
	return m
}

func report(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<10))
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "  %s body=%q auth=%t key=%t\n", r.Method, b,
		r.Header.Get("Authorization") != "",
		r.Header.Get("X-Api-Key") != "")
}

// tag::send[]
func send(w io.Writer, c *http.Client, method, path string,
	body io.Reader) error {
	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method,
		"http://api.example.com"+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer k7Qx")
	req.Header.Set("X-Api-Key", "k7Qx")
	resp, err := c.Do(req)
	if err != nil {
		fmt.Fprintf(w, "%s %s: %v\n", method, path, err)
		return nil
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<10))
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%s %s: %d, %d bytes\n%s", method, path,
		resp.StatusCode, len(b), b)
	return nil
}

// end::send[]

// tag::same-origin[]
func sameOrigin(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return errors.New("too many redirects")
	}
	first := via[0].URL
	if req.URL.Scheme != first.Scheme || req.URL.Host != first.Host {
		return errors.New("redirect to other origin")
	}
	return nil
}

// end::same-origin[]

func run(w io.Writer) error {
	srv := httptest.NewServer(handlers())
	defer srv.Close()
	c := srv.Client()
	// tag::requests[]
	err := errors.Join(
		send(w, c, "DELETE", "/found", nil),
		send(w, c, "POST", "/found", strings.NewReader("oak")),
		send(w, c, "POST", "/moved", strings.NewReader("oak")),
		send(w, c, "POST", "/moved",
			io.MultiReader(strings.NewReader("oak"))),
		send(w, c, "GET", "/away", nil),
	)
	if err != nil {
		return err
	}
	c.CheckRedirect = sameOrigin
	return send(w, c, "GET", "/away", nil)
	// end::requests[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
