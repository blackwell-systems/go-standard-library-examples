package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

// tag::catalog[]
type catalog struct {
	mu    sync.Mutex
	names map[string]string
}

func (c *catalog) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	c.mu.Lock()
	name, ok := c.names[id]
	c.mu.Unlock()
	if !ok {
		http.Error(w, "no such record", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, name)
}

// end::catalog[]

// tag::read-only[]
func readOnly(next http.Handler) http.Handler {
	check := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "read only", http.StatusMethodNotAllowed)
			return
		}
		next.ServeHTTP(w, r)
	}
	return http.HandlerFunc(check)
}

// end::read-only[]

func run(w io.Writer) error {
	// tag::serve[]
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler: readOnly(&catalog{names: map[string]string{
			"7": "oak",
		}}),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	// end::serve[]

	// tag::fetch[]
	base := "http://" + ln.Addr().String()
	client := &http.Client{
		Transport: &http.Transport{},
		Timeout:   5 * time.Second,
	}
	defer client.CloseIdleConnections()
	fetch := func(method, path string) error {
		req, err := http.NewRequest(method, base+path, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<10))
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s %s: %d %q\n", method, path,
			resp.StatusCode, b)
		return nil
	}
	// end::fetch[]
	for _, x := range [][2]string{
		{"GET", "/?id=7"}, {"GET", "/?id=8"}, {"DELETE", "/?id=7"},
	} {
		if err := fetch(x[0], x[1]); err != nil {
			srv.Close()
			return err
		}
	}
	if err := srv.Close(); err != nil {
		return err
	}
	if err := <-served; err != http.ErrServerClosed {
		return err
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
