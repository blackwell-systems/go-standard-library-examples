package main

import (
	"fmt"
	"io"
	"net/url"
	"os"
)

func run(w io.Writer) error {
	// tag::parse[]
	u, err := url.Parse("https://api.example.test/trees?" +
		"role=read&role=admin&empty=&bad=%zz&x=1;y=2")
	if err != nil {
		return err
	}
	q, err := url.ParseQuery(u.RawQuery)
	fmt.Fprintf(w, "%q error: %t\n", q, err != nil)
	fmt.Fprintf(w, "%q %q %t %t\n", q.Get("role"), q.Get("empty"),
		q.Has("empty"), q.Has("bad"))
	fmt.Fprintf(w, "%q\n", u.Query()) // The same values, without the error.
	// end::parse[]

	// tag::change[]
	u, err = url.Parse("https://api.example.test/trees?page=2")
	if err != nil {
		return err
	}
	u.Query().Set("page", "3") // Changes a temporary map.
	fmt.Fprintln(w, u)

	q = u.Query()
	q.Del("page")
	q.Set("empty", "")
	q.Add("tag", "a b")
	q.Add("tag", "a+b")
	u.RawQuery = q.Encode()
	fmt.Fprintln(w, u)
	// end::change[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
