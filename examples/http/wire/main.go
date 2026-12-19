package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// tag::write-request[]
func writeRequest(w io.Writer, proxy bool) error {
	body := io.MultiReader(strings.NewReader("oak"))
	r, err := http.NewRequest(http.MethodPost,
		"http://example.com/records?tag=tree", body)
	if err != nil {
		return err
	}
	r.Header.Set("User-Agent", "catalog/1.0")
	r.Header.Set("Content-Length", "999")
	if proxy {
		return r.WriteProxy(w)
	}
	return r.Write(w)
}

// end::write-request[]

// tag::read-response[]
func readResponse(w io.Writer, method string) error {
	const raw = "HTTP/1.1 200 OK\r\nContent-Length: 3\r\n\r\n"
	resp, err := http.ReadResponse(
		bufio.NewReader(strings.NewReader(raw)),
		&http.Request{Method: method})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	fmt.Fprintf(w, "%s: length=%d read=%d err=%v\n", method,
		resp.ContentLength, len(b), err)
	return nil
}

// end::read-response[]

func run(w io.Writer) error {
	for _, proxy := range []bool{false, true} {
		var b strings.Builder
		if err := writeRequest(&b, proxy); err != nil {
			return err
		}
		text := strings.ReplaceAll(b.String(), "\r\n", "\n")
		if proxy {
			text, _, _ = strings.Cut(text, "\n")
			text += "\n\n"
		}
		fmt.Fprint(w, text)
	}
	for _, method := range []string{"HEAD", "GET"} {
		if err := readResponse(w, method); err != nil {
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
