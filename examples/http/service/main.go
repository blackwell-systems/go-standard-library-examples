package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sync/atomic"
	"time"
)

// tag::lossy[]
// lossy completes one exchange and then loses the response.
type lossy struct {
	http.RoundTripper
	lose atomic.Bool
}

func (t *lossy) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := t.RoundTripper.RoundTrip(r)
	if err != nil || !t.lose.CompareAndSwap(true, false) {
		return resp, err
	}
	resp.Body.Close()
	return nil, errors.New("connection lost")
}

// end::lossy[]

func run(w io.Writer) error {
	ctx, cancel := context.WithTimeout(
		context.Background(), 10*time.Second)
	defer cancel()
	st := newStore()
	srv := httptest.NewServer(st.handler(bearer("k7Q")))
	defer srv.Close()

	tr := &http.Transport{}
	defer tr.CloseIdleConnections()
	link := &lossy{RoundTripper: tr}
	svc := service{
		client: &http.Client{
			Transport: link,
			Timeout:   5 * time.Second,
			CheckRedirect: func(*http.Request,
				[]*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		base:  srv.URL,
		token: "k7Q",
	}
	show := func(id, name string) {
		receipt, err := svc.submit(ctx, id, Record{name})
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		fmt.Fprintf(w, "%s %s: %+v, %v, stored: %d\n",
			id, name, receipt, err, st.count())
	}
	// tag::use[]
	show("a1", "oak")
	show("a1", "oak")
	show("a1", "elm")
	link.lose.Store(true)
	show("b2", "ash")
	show("b2", "ash")
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
