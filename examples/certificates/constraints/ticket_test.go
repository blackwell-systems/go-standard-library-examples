package constraints

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// tag::ticket-protection[]
func ticketProtection(p *tls.Config) *tls.Config {
	return &tls.Config{
		MinVersion:    tls.VersionTLS13,
		WrapSession:   p.EncryptTicket,
		UnwrapSession: p.DecryptTicket,
	}
}

// end::ticket-protection[]

func TestTicketRotationAndState(t *testing.T) {
	root := root(t, 50, "ticket test root")
	leaf := issue(t, leafTemplate(51, "service.allowed.test"), key(t), root)
	protector := &tls.Config{Time: func() time.Time { return now }}
	var old, next [32]byte
	for _, k := range []*[32]byte{&old, &next} {
		if _, e := rand.Read(k[:]); e != nil {
			t.Fatal(e)
		}
	}
	protector.SetSessionTicketKeys([][32]byte{old})
	cfg := ticketProtection(protector)
	cfg.Time = func() time.Time { return now }
	cfg.Certificates = []tls.Certificate{{Certificate: [][]byte{leaf.cert.Raw}, PrivateKey: leaf.key, Leaf: leaf.cert}}
	var wraps, unwraps, misses atomic.Int32
	cfg.WrapSession = func(cs tls.ConnectionState, s *tls.SessionState) ([]byte, error) {
		s.Extra = append(s.Extra, []byte("fixture:1"))
		raw, e := s.Bytes()
		if e != nil {
			return nil, e
		}
		decoded, e := tls.ParseSessionState(raw)
		if e != nil {
			return nil, e
		}
		if len(decoded.Extra) == 0 || !bytes.Equal(decoded.Extra[len(decoded.Extra)-1], []byte("fixture:1")) {
			return nil, errors.New("session extra lost")
		}
		// Serialization is not the authenticated envelope boundary.
		ticket, e := protector.EncryptTicket(cs, decoded)
		if e != nil {
			return nil, e
		}
		damaged := bytes.Clone(ticket)
		damaged[len(damaged)-1] ^= 1
		invalid, e := protector.DecryptTicket(damaged, cs)
		if e != nil || invalid != nil {
			return nil, errors.New("damaged ticket accepted")
		}
		wraps.Add(1)
		return ticket, nil
	}
	cfg.UnwrapSession = func(ticket []byte, cs tls.ConnectionState) (*tls.SessionState, error) {
		unwraps.Add(1)
		s, e := protector.DecryptTicket(ticket, cs)
		if e == nil && s == nil {
			misses.Add(1)
		}
		return s, e
	}
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "ok") }))
	s.TLS = cfg
	s.StartTLS()
	t.Cleanup(s.Close)
	makeClient := func() *http.Client {
		tr := &http.Transport{DisableKeepAlives: true, TLSClientConfig: &tls.Config{RootCAs: pool(root), ServerName: "service.allowed.test", MinVersion: tls.VersionTLS13, Time: func() time.Time { return now }, ClientSessionCache: tls.NewLRUClientSessionCache(4)}}
		t.Cleanup(tr.CloseIdleConnections)
		return &http.Client{Transport: tr, Timeout: 3 * time.Second}
	}
	check := func(c *http.Client, resumed bool) {
		t.Helper()
		r, e := c.Get(s.URL)
		if e != nil {
			t.Fatal(e)
		}
		defer r.Body.Close()
		b, e := io.ReadAll(io.LimitReader(r.Body, 3))
		if e != nil || string(b) != "ok" || r.StatusCode != 200 || r.TLS == nil || len(r.TLS.VerifiedChains) == 0 || r.TLS.DidResume != resumed {
			t.Fatalf("exchange failed: %v, resumed wanted %t", e, resumed)
		}
	}
	a, b := makeClient(), makeClient()
	check(a, false)
	check(b, false)
	if wraps.Load() != 2 || unwraps.Load() != 0 {
		t.Fatal("initial tickets")
	}
	// tag::rotate-ticket-keys[]
	protector.SetSessionTicketKeys([][32]byte{next, old})
	check(a, true) // the old key can still decrypt A's ticket
	protector.SetSessionTicketKeys([][32]byte{next})
	check(b, false) // B's old ticket no longer decrypts
	// end::rotate-ticket-keys[]
	if wraps.Load() != 4 || unwraps.Load() != 2 || misses.Load() != 1 {
		t.Fatalf("ticket counts %d/%d/%d", wraps.Load(), unwraps.Load(), misses.Load())
	}
	check(a, true) // A received a replacement ticket under next
	if misses.Load() != 1 {
		t.Fatal("replacement ticket was not usable")
	}
}
