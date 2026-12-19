package constraints

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"math/big"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var now = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

type credential struct {
	cert *x509.Certificate
	key  ed25519.PrivateKey
}

func key(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	_, k, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	return k
}
func template(serial int64, name string, ca bool) *x509.Certificate {
	c := &x509.Certificate{SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: name}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), BasicConstraintsValid: true, IsCA: ca, KeyUsage: x509.KeyUsageDigitalSignature}
	if ca {
		c.KeyUsage = x509.KeyUsageCertSign
	}
	return c
}
func issue(t *testing.T, tmpl *x509.Certificate, k ed25519.PrivateKey, parent credential) credential {
	t.Helper()
	if parent.cert == nil {
		parent = credential{tmpl, k}
	}
	der, e := x509.CreateCertificate(rand.Reader, tmpl, parent.cert, k.Public(), parent.key)
	if e != nil {
		t.Fatal(e)
	}
	c, e := x509.ParseCertificate(der)
	if e != nil {
		t.Fatal(e)
	}
	return credential{c, k}
}
func root(t *testing.T, serial int64, name string) credential {
	t.Helper()
	return issue(t, template(serial, name, true), key(t), credential{})
}
func pool(cs ...credential) *x509.CertPool {
	p := x509.NewCertPool()
	for _, c := range cs {
		p.AddCert(c.cert)
	}
	return p
}
func leafTemplate(serial int64, names ...string) *x509.Certificate {
	c := template(serial, "synthetic leaf", false)
	c.DNSNames = names
	c.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	return c
}
func options(r *x509.CertPool, inter ...credential) x509.VerifyOptions {
	return x509.VerifyOptions{Roots: r, Intermediates: pool(inter...), CurrentTime: now, DNSName: "service.allowed.test"}
}
func expectInvalid(t *testing.T, e error, reason x509.InvalidReason) {
	t.Helper()
	var x x509.CertificateInvalidError
	if !errors.As(e, &x) || x.Reason != reason {
		t.Fatalf("expected reason %v, got %v", reason, e)
	}
}

// tag::verify-options[]
func verifyPeer(c *x509.Certificate, roots, candidates *x509.CertPool,
	name string, at time.Time) ([][]*x509.Certificate, error) {
	if roots == nil || name == "" || at.IsZero() {
		return nil, errors.New("explicit trust, name and time required")
	}
	return c.Verify(x509.VerifyOptions{
		Roots: roots, Intermediates: candidates,
		DNSName: name, CurrentTime: at,
		KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	})
}

// end::verify-options[]

func TestNamesAcrossAllSANs(t *testing.T) {
	r := root(t, 1, "root")
	it := template(2, "constrained CA", true)
	it.PermittedDNSDomainsCritical = true
	it.PermittedDNSDomains = []string{".allowed.test"}
	it.ExcludedDNSDomains = []string{".blocked.allowed.test"}
	inter := issue(t, it, key(t), r)
	for _, tc := range []struct {
		name  string
		names []string
		ok    bool
	}{
		{"allowed", []string{"service.allowed.test", "other.allowed.test"}, true},
		{"extra outside", []string{"service.allowed.test", "outside.test"}, false},
		{"extra excluded", []string{"service.allowed.test", "x.blocked.allowed.test"}, false},
		{"extra apex", []string{"service.allowed.test", "allowed.test"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := issue(t, leafTemplate(3, tc.names...), key(t), inter)
			if e := l.cert.VerifyHostname("service.allowed.test"); e != nil {
				t.Fatal("hostname control", e)
			}
			if e := l.cert.CheckSignatureFrom(inter.cert); e != nil {
				t.Fatal("signature control", e)
			}
			paths, e := verifyPeer(l.cert, pool(r), pool(inter), "service.allowed.test", now)
			if tc.ok {
				if e != nil || len(paths) != 1 {
					t.Fatal(e)
				}
				return
			}
			if e == nil {
				t.Fatal("constraint not applied to all claimed names")
			}
			// A direct name-constraint failure can be wrapped in UnknownAuthorityError
			// while constructing a path, or returned as CertificateInvalidError.
			var inv x509.CertificateInvalidError
			var unknown x509.UnknownAuthorityError
			if !errors.As(e, &unknown) && (!errors.As(e, &inv) || inv.Reason != x509.CANotAuthorizedForThisName) {
				t.Fatalf("unexpected error category %T", e)
			}
		})
	}
}
func TestPathLengthAndNestedUsage(t *testing.T) {
	r := root(t, 10, "root")
	ca := template(11, "limited", true)
	ca.MaxPathLen = 0
	ca.MaxPathLenZero = true
	inter := issue(t, ca, key(t), r)
	direct := issue(t, leafTemplate(12, "service.allowed.test"), key(t), inter)
	if _, e := direct.cert.Verify(options(pool(r), inter)); e != nil {
		t.Fatal(e)
	}
	sub := issue(t, template(13, "subordinate", true), key(t), inter)
	l := issue(t, leafTemplate(14, "service.allowed.test"), key(t), sub)
	if _, e := l.cert.Verify(options(pool(r), inter, sub)); e == nil {
		t.Fatal("path length ignored")
	}
	ca2 := template(15, "client-only", true)
	ca2.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
	i2 := issue(t, ca2, key(t), r)
	l2 := leafTemplate(16, "service.allowed.test")
	l2.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}
	peer := issue(t, l2, key(t), i2)
	o := options(pool(r), i2)
	_, e := peer.cert.Verify(o)
	expectInvalid(t, e, x509.IncompatibleUsage)
	o.KeyUsages = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}
	if _, e = peer.cert.Verify(o); e != nil {
		t.Fatal("any requested usage", e)
	}
}
func TestUnhandledCriticalExtension(t *testing.T) {
	r := root(t, 20, "root")
	oid := asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 32473, 99}
	for _, critical := range []bool{false, true} {
		tm := leafTemplate(21, "service.allowed.test")
		tm.ExtraExtensions = []pkix.Extension{{Id: oid, Critical: critical, Value: []byte{5, 0}}}
		l := issue(t, tm, key(t), r)
		if e := l.cert.CheckSignatureFrom(r.cert); e != nil {
			t.Fatal(e)
		}
		_, e := l.cert.Verify(options(pool(r)))
		if critical {
			var u x509.UnhandledCriticalExtension
			if !errors.As(e, &u) {
				t.Fatal(e)
			}
		} else if e != nil {
			t.Fatal(e)
		}
	}
}

// tag::root-constraint[]
func constrainedRoots(allowed, other *x509.Certificate,
	reject func([]*x509.Certificate) error) *x509.CertPool {
	roots := x509.NewCertPool()
	roots.AddCertWithConstraint(other, reject)
	roots.AddCert(allowed)
	return roots
}

// end::root-constraint[]

func TestAlternativePathConstraint(t *testing.T) {
	a, b := root(t, 30, "A"), root(t, 31, "B")
	k := key(t)
	ia := issue(t, template(32, "cross-signed CA", true), k, a)
	ib := issue(t, template(33, "cross-signed CA", true), k, b)
	l := issue(t, leafTemplate(34, "service.allowed.test"), key(t), ia)
	all := options(pool(a, b), ia, ib)
	paths, e := l.cert.Verify(all)
	if e != nil || len(paths) != 2 {
		t.Fatalf("two valid paths, got %d: %v", len(paths), e)
	}
	var called atomic.Int32
	reject := func(chain []*x509.Certificate) error {
		called.Add(1)
		return errors.New("fixture trust policy rejects this root")
	}
	all.Roots = constrainedRoots(a.cert, b.cert, reject)
	// Reuse immutable certificate data and pool. Callback state is atomic.
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			paths, e := l.cert.Verify(all)
			if e != nil || len(paths) != 1 {
				t.Errorf("constrained paths %d: %v", len(paths), e)
				return
			}
			if !paths[0][len(paths[0])-1].Equal(a.cert) {
				t.Error("unexpected root")
			}
		}()
	}
	wg.Wait()
	if called.Load() < 8 {
		t.Fatal("constraint not checked")
	}
	only := x509.NewCertPool()
	only.AddCertWithConstraint(b.cert, reject)
	all.Roots = only
	if _, e = l.cert.Verify(all); e == nil {
		t.Fatal("rejected path accepted")
	}
}

func TestExplicitVerificationInputs(t *testing.T) {
	r := root(t, 60, "root")
	l := issue(t, leafTemplate(61, "service.allowed.test"), key(t), r)
	for _, c := range []struct {
		roots *x509.CertPool
		name  string
		at    time.Time
	}{{nil, "service.allowed.test", now}, {pool(r), "", now}, {pool(r), "service.allowed.test", time.Time{}}} {
		if _, e := verifyPeer(l.cert, c.roots, nil, c.name, c.at); e == nil {
			t.Fatal("missing explicit policy accepted")
		}
	}
	if _, e := verifyPeer(l.cert, pool(r), nil, "service.allowed.test", now); e != nil {
		t.Fatal(e)
	}
}
