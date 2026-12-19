package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"time"
)

// tag::commit[]
func reply(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Phase", "before")
	w.Header().Set("Trailer", "X-Complete")
	w.WriteHeader(http.StatusCreated)
	w.Header().Set("X-Phase", "after")
	_, _ = io.WriteString(w, "record")
	w.Header().Set("X-Complete", "yes")
}

// end::commit[]

// tag::inspect[]
func inspect(w io.Writer, resp *http.Response) error {
	fmt.Fprintf(w, "status=%d phase=%s trailer=%q\n",
		resp.StatusCode, resp.Header.Get("X-Phase"),
		resp.Trailer.Get("X-Complete"))
	b, err := io.ReadAll(io.LimitReader(resp.Body, 32))
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "body=%s trailer=%q\n", b,
		resp.Trailer.Get("X-Complete"))
	return nil
}

// end::inspect[]

// tag::write-rules[]
func writeRecord(w http.ResponseWriter, r *http.Request) error {
	switch r.URL.Path {
	case "/empty":
		w.WriteHeader(http.StatusNoContent)
	case "/short":
		w.Header().Set("Content-Length", "3")
	}
	_, err := io.WriteString(w, "record")
	return err
}

// end::write-rules[]

func run(w io.Writer) error {
	writeErr := make(chan error, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/reply", reply)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeErr <- writeRecord(w, r)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 5 * time.Second

	resp, err := client.Get(srv.URL + "/reply")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := inspect(w, resp); err != nil {
		return err
	}
	for _, x := range [][2]string{
		{"GET", "/empty"}, {"GET", "/short"}, {"HEAD", "/record"},
	} {
		req, err := http.NewRequest(x[0], srv.URL+x[1], nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		b, err := io.ReadAll(io.LimitReader(resp.Body, 32))
		resp.Body.Close()
		fmt.Fprintf(w, "%s %s\n write: %v\n client: %d %q %v\n",
			x[0], x[1], <-writeErr, resp.StatusCode, b, err)
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
