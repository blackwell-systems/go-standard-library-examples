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
	u, err := url.Parse(ref)
	if err != nil {
		return nil, err
	}
	dst := base.ResolveReference(u)
	// Compare scheme and authority exactly; the path is not restricted.
	if dst.Scheme != base.Scheme || dst.Host != base.Host ||
		dst.User != nil || dst.Opaque != "" || dst.Fragment != "" {
		return nil, errors.New("destination outside URL policy")
	}
	return dst, nil
}

// end::resolve-policy[]

func run(w io.Writer) error {
	// tag::resolve-use[]
	base, err := url.Parse("https://api.example.test/v1/")
	if err != nil {
		return err
	}
	for _, ref := range []string{
		url.PathEscape("oak/leaf"),
		"../other",
		"/v2/oak",
		"//other.example.test/x",
		"https://api.example.test:443/x",
		"#part",
	} {
		dst, err := resolve(base, ref)
		if err != nil {
			fmt.Fprintf(w, "%s: %v\n", ref, err)
			continue
		}
		fmt.Fprintf(w, "%s: %s\n", ref, dst)
	}
	// end::resolve-use[]

	// tag::join[]
	for _, s := range []string{
		"https://api.example.test/v1", "https://api.example.test/v1/",
	} {
		u, err := url.Parse(s)
		if err != nil {
			return err
		}
		dst, err := u.Parse("oak")
		if err != nil {
			return err
		}
		fmt.Fprintln(w, dst, u.JoinPath("oak"))
	}
	// end::join[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
