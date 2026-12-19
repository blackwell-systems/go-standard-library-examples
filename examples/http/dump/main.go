package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"os"
	"strings"
)

// tag::safe-dump[]
func describe(req *http.Request) ([]byte, error) {
	c := req.Clone(req.Context())
	c.URL.RawQuery = ""
	c.Header = make(http.Header)
	for _, name := range []string{"Accept", "Content-Type"} {
		for _, v := range req.Header.Values(name) {
			c.Header.Add(name, v)
		}
	}
	return httputil.DumpRequestOut(c, false)
}

// end::safe-dump[]

// tag::chunks[]
func chunks(w io.Writer) error {
	var b bytes.Buffer
	cw := httputil.NewChunkedWriter(&b)
	for _, s := range []string{"oak", "leaf"} {
		if _, err := io.WriteString(cw, s); err != nil {
			return err
		}
	}
	if err := cw.Close(); err != nil {
		return err
	}
	fmt.Fprintf(w, "%q\n", b.String())
	for _, s := range []string{b.String(), "4\r\noak"} {
		p, err := io.ReadAll(
			httputil.NewChunkedReader(strings.NewReader(s)))
		fmt.Fprintf(w, "%q %v\n", p, err)
	}
	return nil
}

// end::chunks[]

func run(w io.Writer) error {
	// tag::use[]
	req, err := http.NewRequest(http.MethodPost,
		"https://example.com/records?token=k7Q",
		strings.NewReader(`{"name":"oak"}`))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer k7Q")
	req.Header.Set("Content-Type", "application/json")
	b, err := describe(req)
	if err != nil {
		return err
	}
	fmt.Fprint(w, strings.ReplaceAll(string(b), "\r\n", "\n"))
	// end::use[]
	return chunks(w)
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
