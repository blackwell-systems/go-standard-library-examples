package ech

import (
	"context"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"errors"
	"math/big"
	"net"
	"testing"
	"time"
)

const outer = "public.test"
const inner = "service.test"

var now = time.Date(2035, 1, 2, 0, 0, 0, 0, time.UTC)

func creds(t *testing.T, name string) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Fixture authority"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), BasicConstraintsValid: true, IsCA: true, KeyUsage: x509.KeyUsageCertSign}
	der, err := x509.CreateCertificate(rand.Reader, ca, ca, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	ca, err = x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), DNSNames: []string{name}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, ca, &leafKey.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{leafDER}, PrivateKey: leafKey}, roots
}

func u16(b []byte, n int) []byte { return binary.BigEndian.AppendUint16(b, uint16(n)) }
func vector(b, v []byte) []byte  { return append(u16(b, len(v)), v...) }

// Construct one synthetic ECHConfig for the pinned parser, not a deployment
// encoder. IDs are X25519 KEM, HKDF-SHA256, AES-128-GCM.
func config(t *testing.T, id byte) ([]byte, []byte, []byte) {
	t.Helper()
	k, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	body := vector([]byte{id, 0, 0x20}, k.PublicKey().Bytes())
	body = vector(body, []byte{0, 1, 0, 1})
	body = append(body, 0, byte(len(outer)))
	body = append(body, outer...)
	body = u16(body, 0) // empty extension vector
	single := vector([]byte{0xfe, 0x0d}, body)
	return vector(nil, single), single, k.Bytes()
}

func pair(t *testing.T, client, server *tls.Config) (tls.ConnectionState, error, error) {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err := l.(*net.TCPListener).SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		done <- func() error {
			c, err := l.Accept()
			if err != nil {
				return err
			}
			defer c.Close()
			if err := c.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
				return err
			}
			return tls.Server(c, server).Handshake()
		}()
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	d := tls.Dialer{Config: client}
	c, err := d.DialContext(ctx, "tcp4", l.Addr().String())
	var state tls.ConnectionState
	if c != nil {
		state = c.(*tls.Conn).ConnectionState()
		if deadlineErr := c.SetDeadline(time.Now().Add(3 * time.Second)); deadlineErr != nil {
			c.Close()
			err = deadlineErr
		} else {
			c.Close()
		}
	}
	// Unblock Accept even if client configuration failed before connecting.
	l.Close()
	return state, err, <-done
}

func configs(t *testing.T, name string) (*tls.Config, *tls.Config, []byte, []byte) {
	t.Helper()
	cert, roots := creds(t, name)
	list, single, key := config(t, 1)
	c := &tls.Config{RootCAs: roots, ServerName: inner, MinVersion: tls.VersionTLS13, Time: func() time.Time { return now }, EncryptedClientHelloConfigList: list}
	s := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, Time: func() time.Time { return now }}
	return c, s, single, key
}

// tag::classify-ech[]
func rejected(err error) bool {
	var rejection *tls.ECHRejectionError
	return errors.As(err, &rejection)
}

// end::classify-ech[]

func TestECHRejectionIsNotConnectionSuccess(t *testing.T) {
	c, s, _, _ := configs(t, outer)
	ordinary := 0
	c.VerifyConnection = func(tls.ConnectionState) error { ordinary++; return errors.New("unexpected ordinary callback") }
	state, err, _ := pair(t, c, s)
	var rejection *tls.ECHRejectionError
	if !errors.As(err, &rejection) || !rejected(err) || len(rejection.RetryConfigList) != 0 || state.HandshakeComplete || ordinary != 0 {
		t.Fatal("expected authenticated rejection", err, ordinary)
	}
}

func TestECHRejectionVerification(t *testing.T) {
	c, s, _, _ := configs(t, outer)
	calls, ordinary := 0, 0
	stop := errors.New("fixture rejects provider")
	c.VerifyConnection = func(tls.ConnectionState) error { ordinary++; return errors.New("unexpected ordinary callback") }
	c.VerifyPeerCertificate = func([][]byte, [][]*x509.Certificate) error { ordinary++; return errors.New("unexpected peer callback") }
	c.EncryptedClientHelloRejectionVerify = func(tls.ConnectionState) error {
		calls++
		// A deliberate rejection, never an unconditional acceptance callback.
		return stop
	}
	state, err, _ := pair(t, c, s)
	if !errors.Is(err, stop) || state.HandshakeComplete || calls != 1 || ordinary != 0 {
		t.Fatal("rejection callback", err, calls, ordinary)
	}
}

func TestMalformedECHList(t *testing.T) {
	c, s, _, _ := configs(t, outer)
	c.EncryptedClientHelloConfigList = []byte{0, 5, 0}
	state, err, _ := pair(t, c, s)
	if err == nil || rejected(err) || state.HandshakeComplete {
		t.Fatal("malformed configuration admitted", err)
	}
}

func TestDefaultOuterTrust(t *testing.T) {
	for _, wrongName := range []bool{false, true} {
		name := outer
		if wrongName {
			name = inner
		}
		c, s, _, _ := configs(t, name)
		if !wrongName {
			c.RootCAs = x509.NewCertPool()
		}
		state, err, _ := pair(t, c, s)
		var verification *tls.CertificateVerificationError
		if !errors.As(err, &verification) || rejected(err) || state.HandshakeComplete {
			t.Fatal(wrongName, err)
		}
		if wrongName {
			var hostname x509.HostnameError
			if !errors.As(err, &hostname) {
				t.Fatal(err)
			}
		} else {
			var authority x509.UnknownAuthorityError
			if !errors.As(err, &authority) {
				t.Fatal(err)
			}
		}
	}
}
