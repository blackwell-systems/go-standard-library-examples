package mtls

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

var at = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

type authority struct {
	cert *x509.Certificate
	key  ed25519.PrivateKey
}
type credentials struct {
	roots               *x509.CertPool
	server, good, rogue tls.Certificate
}

func makeRoot(t *testing.T, serial int64) authority {
	t.Helper()
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: "Synthetic CA"}, NotBefore: at.Add(-time.Hour), NotAfter: at.Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, e := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, key)
	if e != nil {
		t.Fatal(e)
	}
	c, e := x509.ParseCertificate(der)
	if e != nil {
		t.Fatal(e)
	}
	return authority{c, key}
}
func issue(t *testing.T, a authority, serial int64, usage x509.ExtKeyUsage, name string) tls.Certificate {
	t.Helper()
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: "Synthetic leaf"}, DNSNames: []string{name}, NotBefore: at.Add(-time.Hour), NotAfter: at.Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{usage}}
	der, e := x509.CreateCertificate(rand.Reader, tmpl, a.cert, pub, a.key)
	if e != nil {
		t.Fatal(e)
	}
	c, e := x509.ParseCertificate(der)
	if e != nil {
		t.Fatal(e)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: c}
}
func fixtures(t *testing.T) credentials {
	t.Helper()
	a := makeRoot(t, 1)
	other := makeRoot(t, 2)
	roots := x509.NewCertPool()
	roots.AddCert(a.cert)
	return credentials{roots, issue(t, a, 3, x509.ExtKeyUsageServerAuth, "service.test"), issue(t, a, 4, x509.ExtKeyUsageClientAuth, "client.test"), issue(t, other, 5, x509.ExtKeyUsageClientAuth, "rogue.test")}
}

// tag::mtls-config[]
func serverConfig(c credentials, v uint16,
	mode tls.ClientAuthType) *tls.Config {
	return &tls.Config{
		Certificates: []tls.Certificate{c.server},
		ClientAuth:   mode,
		ClientCAs:    c.roots,
		MinVersion:   v,
		MaxVersion:   v,
		Time:         func() time.Time { return at }, // fixture clock
	}
}

// end::mtls-config[]
func clientConfig(c credentials, version uint16, presented *tls.Certificate) *tls.Config {
	cfg := &tls.Config{RootCAs: c.roots, ServerName: "service.test", MinVersion: version, MaxVersion: version, Time: func() time.Time { return at }}
	// Force the synthetic test identity even if its CA is not advertised.
	// This is a negative control, not a client-selection recommendation.
	cfg.GetClientCertificate = func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
		if presented == nil {
			return &tls.Certificate{}, nil
		}
		return presented, nil
	}
	return cfg
}
func server(t *testing.T, cfg *tls.Config, h http.Handler) *httptest.Server {
	t.Helper()
	s := httptest.NewUnstartedServer(h)
	s.Config.ErrorLog = log.New(io.Discard, "", 0)
	s.TLS = cfg
	s.StartTLS()
	t.Cleanup(s.Close)
	return s
}
func client(t *testing.T, cfg *tls.Config) *http.Client {
	t.Helper()
	tr := &http.Transport{TLSClientConfig: cfg, DisableKeepAlives: true}
	t.Cleanup(tr.CloseIdleConnections)
	return &http.Client{Transport: tr, Timeout: 3 * time.Second}
}
func request(c *http.Client, s *httptest.Server) (*tls.ConnectionState, error) {
	r, e := c.Get(s.URL)
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	_, e = io.Copy(io.Discard, r.Body)
	if e != nil {
		return nil, e
	}
	if r.StatusCode != 200 {
		return nil, errors.New("unexpected status")
	}
	return r.TLS, nil
}

type observation struct {
	presented, verified bool
	resumed             bool
	state               tls.ConnectionState
}

func handler(out chan<- observation) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		out <- observation{len(r.TLS.PeerCertificates) > 0, len(r.TLS.VerifiedChains) > 0, r.TLS.DidResume, *r.TLS}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ok")
	})
}

// tag::require-verified[]
func verifiedPeer(state tls.ConnectionState) bool {
	return len(state.VerifiedChains) > 0 &&
		len(state.VerifiedChains[0]) > 0
}

// end::require-verified[]

func TestClientAuthMatrix(t *testing.T) {
	c := fixtures(t)
	type expected struct{ ok, presented, verified bool }
	cases := []struct {
		mode tls.ClientAuthType
		want [3]expected
	}{
		{tls.NoClientCert, [3]expected{{true, false, false}, {true, false, false}, {true, false, false}}},
		{tls.RequestClientCert, [3]expected{{true, false, false}, {true, true, false}, {true, true, false}}},
		{tls.RequireAnyClientCert, [3]expected{{false, false, false}, {true, true, false}, {true, true, false}}},
		{tls.VerifyClientCertIfGiven, [3]expected{{true, false, false}, {true, true, true}, {false, false, false}}},
		{tls.RequireAndVerifyClientCert, [3]expected{{false, false, false}, {true, true, true}, {false, false, false}}},
	}
	for _, v := range []uint16{tls.VersionTLS12, tls.VersionTLS13} {
		for _, x := range cases {
			for i, p := range []*tls.Certificate{nil, &c.good, &c.rogue} {
				t.Run(tls.VersionName(v)+"/"+x.mode.String()+"/"+[]string{"none", "trusted", "untrusted"}[i], func(t *testing.T) {
					out := make(chan observation, 1)
					s := server(t, serverConfig(c, v, x.mode), handler(out))
					cl := client(t, clientConfig(c, v, p))
					state, e := request(cl, s)
					want := x.want[i]
					if (e == nil) != want.ok {
						t.Fatalf("request result: %v", e)
					}
					if !want.ok {
						select {
						case <-out:
							t.Fatal("rejected handshake invoked handler")
						default:
						}
						return
					}
					if len(state.VerifiedChains) == 0 {
						t.Fatal("client lost server verification")
					}
					select {
					case o := <-out:
						if o.presented != want.presented || o.verified != want.verified || verifiedPeer(o.state) != want.verified {
							t.Fatalf("server presented=%t verified=%t", o.presented, o.verified)
						}
					default:
						t.Fatal("handler not invoked")
					}
				})
			}
		}
	}
}

func TestResumptionAcrossConfigClone(t *testing.T) {
	c := fixtures(t)
	base := serverConfig(c, tls.VersionTLS13, tls.RequireAndVerifyClientCert)
	// Test-specific random ticket key, no exported session material.
	var key [32]byte
	if _, e := rand.Read(key[:]); e != nil {
		t.Fatal(e)
	}
	base.SetSessionTicketKeys([][32]byte{key})
	var peerBase, peerClone, connBase, connClone atomic.Int32
	var reject atomic.Bool
	base.VerifyPeerCertificate = func(_ [][]byte, chains [][]*x509.Certificate) error {
		peerBase.Add(1)
		if len(chains) == 0 {
			return errors.New("no verified client")
		}
		return nil
	}
	base.VerifyConnection = func(s tls.ConnectionState) error {
		connBase.Add(1)
		if !verifiedPeer(s) {
			return errors.New("no verified client")
		}
		return nil
	}
	clone := base.Clone()
	clone.VerifyPeerCertificate = func(_ [][]byte, chains [][]*x509.Certificate) error {
		peerClone.Add(1)
		if len(chains) == 0 {
			return errors.New("no verified client")
		}
		return nil
	}
	// tag::resume-policy[]
	clone.VerifyConnection = func(s tls.ConnectionState) error {
		connClone.Add(1)
		if reject.Load() || !verifiedPeer(s) {
			return errors.New("fixture policy denied")
		}
		return nil
	}
	// end::resume-policy[]
	var chooseClone atomic.Bool
	base.GetConfigForClient = func(*tls.ClientHelloInfo) (*tls.Config, error) {
		if chooseClone.Load() {
			return clone, nil
		}
		return nil, nil
	}
	out := make(chan observation, 3)
	s := server(t, base, handler(out))
	cfg := clientConfig(c, tls.VersionTLS13, &c.good)
	cfg.ClientSessionCache = tls.NewLRUClientSessionCache(4)
	cl := client(t, cfg)
	first, e := request(cl, s)
	if e != nil || first.DidResume {
		t.Fatal("full handshake", e)
	}
	o1 := <-out
	if o1.resumed || !o1.verified {
		t.Fatal("first server state")
	}
	chooseClone.Store(true)
	second, e := request(cl, s)
	if e != nil || !second.DidResume {
		t.Fatal("expected resumed handshake", e)
	}
	o2 := <-out
	if !o2.resumed || !o2.verified {
		t.Fatal("resumed server state")
	}
	if peerBase.Load() != 1 || connBase.Load() != 1 || peerClone.Load() != 0 || connClone.Load() != 1 {
		t.Fatalf("callback counts %d %d %d %d", peerBase.Load(), connBase.Load(), peerClone.Load(), connClone.Load())
	}
	reject.Store(true)
	if _, e = request(cl, s); e == nil {
		t.Fatal("resumed policy must reject")
	}
	if peerClone.Load() != 0 || connClone.Load() != 2 {
		t.Fatal("policy callback not applied to resumed request")
	}
	select {
	case <-out:
		t.Fatal("denial reached application")
	default:
	}
}

func TestExporterAgreement(t *testing.T) {
	c := fixtures(t)
	out := make(chan observation, 1)
	s := server(t, serverConfig(c, tls.VersionTLS13, tls.RequireAndVerifyClientCert), handler(out))
	cl := client(t, clientConfig(c, tls.VersionTLS13, &c.good))
	state, e := request(cl, s)
	if e != nil {
		t.Fatal(e)
	}
	o := <-out
	a, e := state.ExportKeyingMaterial("fixture-purpose", []byte("context"), 32)
	if e != nil {
		t.Fatal(e)
	}
	b, e := o.state.ExportKeyingMaterial("fixture-purpose", []byte("context"), 32)
	if e != nil || !bytes.Equal(a, b) || len(a) != 32 {
		t.Fatal("export agreement", e)
	}
	other, e := state.ExportKeyingMaterial("other-purpose", []byte("context"), 32)
	if e != nil || bytes.Equal(a, other) {
		t.Fatal("observed label separation", e)
	}
}

func TestTicketsDisabled(t *testing.T) {
	c := fixtures(t)
	cfg := serverConfig(c, tls.VersionTLS13, tls.RequireAndVerifyClientCert)
	cfg.SessionTicketsDisabled = true
	var peer, conn atomic.Int32
	cfg.VerifyPeerCertificate = func(_ [][]byte, chains [][]*x509.Certificate) error {
		peer.Add(1)
		if len(chains) == 0 {
			return errors.New("no verified client")
		}
		return nil
	}
	cfg.VerifyConnection = func(s tls.ConnectionState) error {
		conn.Add(1)
		if !verifiedPeer(s) {
			return errors.New("no verified client")
		}
		return nil
	}
	out := make(chan observation, 2)
	srv := server(t, cfg, handler(out))
	cc := clientConfig(c, tls.VersionTLS13, &c.good)
	cc.ClientSessionCache = tls.NewLRUClientSessionCache(4)
	cl := client(t, cc)
	for range 2 {
		state, e := request(cl, srv)
		if e != nil || state.DidResume {
			t.Fatal("expected full handshake", e)
		}
		o := <-out
		if o.resumed || !o.verified {
			t.Fatal("unexpected server state")
		}
	}
	if peer.Load() != 2 || conn.Load() != 2 {
		t.Fatal("expected both callbacks on both full handshakes")
	}
}
