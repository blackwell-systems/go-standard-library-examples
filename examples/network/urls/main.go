package main

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
)

// tag::resolve-policy[]
func resolve(base *url.URL, ref string) (*url.URL, error) {
	if base == nil || base.Scheme != "https" || base.Host == "" ||
		base.User != nil || base.Opaque != "" {
		return nil, errors.New("invalid configured base")
	}
	u, e := url.Parse(ref)
	if e != nil {
		return nil, e
	}
	dst := base.ResolveReference(u)
	// Deliberate exact-authority policy, not DNS or path admission.
	if dst.Scheme != base.Scheme || dst.Host != base.Host ||
		dst.User != nil || dst.Opaque != "" || dst.Fragment != "" {
		return nil, errors.New("destination outside URL policy")
	}
	return dst, nil
}

// end::resolve-policy[]
func run(w io.Writer) error {
	base, e := url.Parse("https://api.example.test/v1/")
	if e != nil {
		return e
	}
	dst, e := resolve(base, url.PathEscape("oak/leaf"))
	if e != nil {
		return e
	}
	q := url.Values{"tag": {"a b", "a+b"}, "empty": {""}}
	dst.RawQuery = q.Encode()
	_, e = fmt.Fprintf(w, "path=%s\nescaped=%s\nquery=%s\n", dst.Path, dst.EscapedPath(), dst.RawQuery)
	return e
}
func main() {
	if e := run(os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
