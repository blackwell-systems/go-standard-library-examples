package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"time"
)

// tag::writer[]
type countingWriter struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (w *countingWriter) WriteHeader(code int) {
	if w.status == 0 && code >= 200 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *countingWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(p)
	w.bytes += int64(n)
	return n, err
}

func (w *countingWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// end::writer[]

// tag::middleware[]
func logged(next http.Handler,
	done func(status int, bytes int64)) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			cw := &countingWriter{ResponseWriter: w}
			next.ServeHTTP(cw, r)
			if cw.status == 0 {
				cw.status = http.StatusOK
			}
			done(cw.status, cw.bytes)
		})
}

// end::middleware[]

// tag::stream[]
func twoLines(proceed <-chan struct{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, direct := w.(http.Flusher)
		fmt.Fprintf(w, "Flusher: %t\n", direct)
		err := http.NewResponseController(w).Flush()
		if err != nil {
			return
		}
		select {
		case <-proceed:
			fmt.Fprintln(w, "second line")
		case <-r.Context().Done():
		}
	}
}

// end::stream[]

func run(w io.Writer) error {
	proceed := make(chan struct{})
	summary := make(chan string, 1)
	srv := httptest.NewServer(logged(twoLines(proceed),
		func(status int, bytes int64) {
			summary <- fmt.Sprintf("status=%d bytes=%d", status, bytes)
		}))
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 10 * time.Second
	// tag::read[]
	resp, err := client.Get(srv.URL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	lines := bufio.NewReader(io.LimitReader(resp.Body, 1<<10))
	first, err := lines.ReadString('\n')
	if err != nil {
		return err
	}
	fmt.Fprint(w, first)
	close(proceed)
	rest, err := io.ReadAll(lines)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%s%s\n", rest, <-summary)
	// end::read[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
