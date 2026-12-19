package main

import (
	"fmt"
	"io"
	"net/url"
	"os"
)

func run(w io.Writer) error {
	// tag::fields[]
	u, err := url.Parse("https://[2001:db8::1]:8443/a%2Fb?q=a+b#x%2Fy")
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "host:", u.Host, u.Hostname(), u.Port())
	fmt.Fprintln(w, "path:", u.Path, u.EscapedPath())
	fmt.Fprintln(w, "query:", u.RawQuery)
	fmt.Fprintln(w, "fragment:", u.Fragment, u.EscapedFragment())
	fmt.Fprintln(w, "request:", u.RequestURI())
	// end::fields[]

	// tag::contexts[]
	for _, s := range []string{
		"localhost:8080/x", "api.example.test/x", "192.0.2.9:8080/x",
	} {
		u, err := url.Parse(s)
		if err != nil {
			fmt.Fprintf(w, "%s: error\n", s)
			continue
		}
		_, reqErr := url.ParseRequestURI(s)
		fmt.Fprintf(w, "%s: scheme %q, host %q, path %q, %t\n",
			s, u.Scheme, u.Host, u.Path, reqErr == nil)
	}
	// end::contexts[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
