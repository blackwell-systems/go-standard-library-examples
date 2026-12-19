package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
)

// tag::suffixes[]
// suffixes treats the last label of a name as a public suffix.
// Real domains need a maintained list.
type suffixes struct{}

func (suffixes) PublicSuffix(domain string) string {
	return domain[strings.LastIndex(domain, ".")+1:]
}

func (suffixes) String() string { return "last label only" }

// end::suffixes[]

func show(w io.Writer, jar http.CookieJar, rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	var names []string
	for _, c := range jar.Cookies(u) {
		names = append(names, c.Name)
	}
	fmt.Fprintf(w, "%s %v\n", rawURL, names)
	return nil
}

func run(w io.Writer) error {
	origin := &url.URL{Scheme: "https", Host: "api.shop.example",
		Path: "/records/new"}
	// tag::jar-scope[]
	jar, err := cookiejar.New(&cookiejar.Options{
		PublicSuffixList: suffixes{},
	})
	if err != nil {
		return err
	}
	jar.SetCookies(origin, []*http.Cookie{
		{Name: "host", Value: "1", Path: "/"},
		{Name: "domain", Value: "2",
			Domain: "shop.example", Path: "/"},
		{Name: "secure", Value: "3",
			Secure: true, Path: "/records"},
		{Name: "expired", Value: "4", MaxAge: -1},
		{Name: "public", Value: "5",
			Domain: "example", Path: "/"},
	})
	// end::jar-scope[]
	for _, u := range []string{
		"https://api.shop.example/records/7",
		"http://api.shop.example/records/7",
		"https://api.shop.example/recordset",
		"https://www.shop.example/records/7",
		"https://other.example/records/7",
	} {
		if err := show(w, jar, u); err != nil {
			return err
		}
	}
	// tag::delete[]
	for _, path := range []string{"/", "/records"} {
		jar.SetCookies(origin, []*http.Cookie{
			{Name: "secure", Path: path, MaxAge: -1},
		})
		fmt.Fprintf(w, "after deletion for %s\n  ", path)
		err := show(w, jar, "https://api.shop.example/records/7")
		if err != nil {
			return err
		}
	}
	// end::delete[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
