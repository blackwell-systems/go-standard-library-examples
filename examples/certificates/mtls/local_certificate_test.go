//go:build go1.27

package mtls

import (
	"bytes"
	"crypto/tls"
	"testing"
)

func TestLocalCertificateOnlyOnFullHandshake(t *testing.T) {
	c := fixtures(t)
	out := make(chan observation, 2)
	srv := server(t, serverConfig(c, tls.VersionTLS13, tls.RequireAndVerifyClientCert), handler(out))
	cfg := clientConfig(c, tls.VersionTLS13, &c.good)
	cfg.ClientSessionCache = tls.NewLRUClientSessionCache(4)
	cl := client(t, cfg)
	a, e := request(cl, srv)
	if e != nil || a.DidResume {
		t.Fatal("full handshake", e)
	}
	b := <-out
	if len(a.LocalCertificate) != 1 || !bytes.Equal(a.LocalCertificate[0], c.good.Certificate[0]) {
		t.Fatal("client local chain")
	}
	if len(b.state.LocalCertificate) != 1 || !bytes.Equal(b.state.LocalCertificate[0], c.server.Certificate[0]) {
		t.Fatal("server local chain")
	}
	a, e = request(cl, srv)
	if e != nil || !a.DidResume {
		t.Fatal("resumed handshake", e)
	}
	b = <-out
	if len(a.LocalCertificate) != 0 || len(b.state.LocalCertificate) != 0 || !b.resumed {
		t.Fatal("local certificate on resumed connection")
	}
	if !b.verified || len(a.VerifiedChains) == 0 {
		t.Fatal("verified peer identity lost on resumption")
	}
}
