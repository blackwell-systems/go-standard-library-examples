package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func run(w io.Writer) error {
	// tag::fields[]
	h := make(http.Header)
	h.Add("accept-language", "en")
	h.Add("Accept-Language", "de")
	h.Set("Authorization", "Basic b2FrOmxlYWY=")
	fmt.Fprintln(w, h.Get("ACCEPT-LANGUAGE"))
	fmt.Fprintln(w, h.Values("Accept-Language"))
	// end::fields[]

	// tag::exclude[]
	for _, key := range []string{"authorization", "Authorization"} {
		var b bytes.Buffer
		err := h.WriteSubset(&b, map[string]bool{key: true})
		if err != nil {
			return err
		}
		leaked := bytes.Contains(b.Bytes(), []byte("Basic"))
		fmt.Fprintf(w, "exclude %q: leaked=%t\n", key, leaked)
	}
	// end::exclude[]

	// tag::dates[]
	zone := time.FixedZone("", 2*60*60)
	noon := time.Date(2026, 1, 2, 12, 0, 0, 0, zone)
	fmt.Fprintln(w, noon.Format(http.TimeFormat))
	fmt.Fprintln(w, noon.UTC().Format(http.TimeFormat))
	// end::dates[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
