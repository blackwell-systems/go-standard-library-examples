package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
)

// tag::describe[]
func describe(w io.Writer, r *http.Request) error {
	err := r.ParseForm()
	rest, readErr := io.ReadAll(r.Body)
	if readErr != nil {
		return readErr
	}
	fmt.Fprintf(w, "err=%v\n", err)
	fmt.Fprintf(w, "  Form=%q PostForm=%q unread=%d\n",
		r.Form["name"], r.PostForm["name"], len(rest))
	return nil
}

// end::describe[]

func run(w io.Writer) error {
	const urlencoded = "application/x-www-form-urlencoded"
	// tag::cases[]
	for _, x := range []struct{ query, contentType, body string }{
		{"name=query", urlencoded, "name=oak&name=elm"},
		{"name=query", "application/json", `{"name":"oak"}`},
		{"name=%zz", urlencoded, "name=oak"},
	} {
		r := httptest.NewRequest("POST", "/records?"+x.query,
			strings.NewReader(x.body))
		r.Header.Set("Content-Type", x.contentType)
		if err := describe(w, r); err != nil {
			return err
		}
	}
	// end::cases[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
