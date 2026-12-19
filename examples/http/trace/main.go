package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/textproto"
	"os"
	"strings"
	"sync"
	"time"
)

// tag::events[]
type events struct {
	mu   sync.Mutex
	list []string
}

func (e *events) add(format string, args ...any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.list = append(e.list, fmt.Sprintf(format, args...))
}

func (e *events) String() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return strings.Join(e.list, "; ")
}

// end::events[]

// tag::trace[]
func (e *events) trace() *httptrace.ClientTrace {
	return &httptrace.ClientTrace{
		GetConn: func(string) { e.add("get connection") },
		ConnectDone: func(_, _ string, err error) {
			e.add("connected, error %v", err)
		},
		GotConn: func(i httptrace.GotConnInfo) {
			e.add("got connection, reused=%t", i.Reused)
		},
		Got1xxResponse: func(code int,
			_ textproto.MIMEHeader) error {
			e.add("status %d", code)
			return nil
		},
		PutIdleConn: func(err error) {
			e.add("returned to pool, error %v", err)
		},
	}
}

// end::trace[]

// tag::fetch[]
func fetch(c *http.Client, url string) (*events, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second)
	defer cancel()
	e := new(events)
	ctx = httptrace.WithClientTrace(ctx, e.trace())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<10))
	e.add("final status %d", resp.StatusCode)
	return e, err
}

// end::fetch[]

func run(w io.Writer) error {
	m := http.NewServeMux()
	m.HandleFunc("/record", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusEarlyHints)
		fmt.Fprint(w, "oak")
	})
	m.Handle("/old", http.RedirectHandler("/record", http.StatusFound))
	srv := httptest.NewServer(m)
	defer srv.Close()
	for _, path := range []string{"/record", "/old"} {
		e, err := fetch(srv.Client(), srv.URL+path)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s\n  %s\n", path,
			strings.ReplaceAll(e.String(), "; ", "\n  "))
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
