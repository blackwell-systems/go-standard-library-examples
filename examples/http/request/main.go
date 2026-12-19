package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func readString(r io.Reader, n int64) (string, error) {
	b, err := io.ReadAll(io.LimitReader(r, n))
	return string(b), err
}

func run(w io.Writer) error {
	ctx := context.Background()
	// tag::clone[]
	r, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://example.com/records", strings.NewReader("oak"))
	if err != nil {
		return err
	}
	r.Header.Set("X-Record", "original")

	c := r.Clone(ctx)
	c.Header.Set("X-Record", "clone")
	fmt.Fprintln(w, "after Clone:", r.Header.Get("X-Record"))

	s := r.WithContext(ctx)
	s.Header.Set("X-Record", "shallow")
	fmt.Fprintln(w, "after WithContext:", r.Header.Get("X-Record"))
	// end::clone[]

	// tag::bodies[]
	first, err := readString(c.Body, 1)
	if err != nil {
		return err
	}
	rest, err := readString(r.Body, 10)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "clone read %q, original read %q\n", first, rest)

	fresh, err := r.GetBody()
	if err != nil {
		return err
	}
	defer fresh.Close()
	again, err := readString(fresh, 10)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "GetBody read %q\n", again)
	// end::bodies[]

	// tag::lengths[]
	for _, body := range []io.Reader{
		strings.NewReader("oak"),
		io.MultiReader(strings.NewReader("oak")),
		strings.NewReader(""),
	} {
		r, err := http.NewRequestWithContext(ctx, http.MethodPost,
			"https://example.com/records", body)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%T: length=%d GetBody=%t NoBody=%t\n", body,
			r.ContentLength, r.GetBody != nil, r.Body == http.NoBody)
	}
	// end::lengths[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
