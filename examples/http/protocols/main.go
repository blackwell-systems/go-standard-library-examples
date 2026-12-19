package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"time"
)

// tag::transport[]
func newTransport(roots *x509.CertPool) *http.Transport {
	return &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: roots},
		MaxConnsPerHost: 1,
	}
}

func withHTTP2(tr *http.Transport) *http.Transport {
	tr = tr.Clone()
	tr.Protocols = new(http.Protocols)
	tr.Protocols.SetHTTP1(true)
	tr.Protocols.SetHTTP2(true)
	return tr
}

// end::transport[]

func get(ctx context.Context, tr http.RoundTripper,
	url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	return tr.RoundTrip(req)
}

// tag::negotiated[]
func negotiated(ctx context.Context, w io.Writer,
	tr *http.Transport, url string) error {
	resp, err := get(ctx, tr, url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	fmt.Fprintf(w, "%s, ALPN %q\n", resp.Proto,
		resp.TLS.NegotiatedProtocol)
	return nil
}

// end::negotiated[]

// tag::overlap[]
func overlap(ctx context.Context, w io.Writer,
	tr *http.Transport, url string) error {
	slow, err := get(ctx, tr, url+"/slow")
	if err != nil {
		return err
	}
	defer slow.Body.Close()
	fast, err := get(ctx, tr, url+"/fast")
	if err != nil {
		return err
	}
	defer fast.Body.Close()
	b, err := io.ReadAll(io.LimitReader(fast.Body, 64))
	fmt.Fprintf(w, "during the slow response: %s\n", b)
	return err
}

// end::overlap[]

func run(w io.Writer) error {
	m := http.NewServeMux()
	m.HandleFunc("/fast", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "fast")
	})
	m.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		_ = http.NewResponseController(w).Flush()
		<-r.Context().Done()
	})
	srv := httptest.NewUnstartedServer(m)
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// tag::requests[]
	tr := newTransport(roots)
	defer tr.CloseIdleConnections()
	tr2 := withHTTP2(tr)
	defer tr2.CloseIdleConnections()
	return errors.Join(
		negotiated(ctx, w, tr, srv.URL+"/fast"),
		negotiated(ctx, w, tr2, srv.URL+"/fast"),
		overlap(ctx, w, tr2, srv.URL),
	)
	// end::requests[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
