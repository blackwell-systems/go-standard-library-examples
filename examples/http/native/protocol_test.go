//go:build go1.27

package native

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestExplicitProtocolPolicy(t *testing.T) {
	var p http.Protocols
	if p.HTTP1() || p.HTTP2() || p.UnencryptedHTTP2() {
		t.Fatal("zero set")
	}
	p.SetHTTP1(true)
	p.SetHTTP2(true)
	p.SetHTTP1(false)
	p.SetUnencryptedHTTP2(true)
	if p.HTTP1() || !p.HTTP2() || !p.UnencryptedHTTP2() {
		t.Fatal(p.String())
	}
	// Only TLS HTTP/2 is enabled in this controlled exchange.
	p.SetUnencryptedHTTP2(false)
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(r.Proto)) }))
	s.EnableHTTP2 = true
	s.Config.Protocols = &p
	s.Config.HTTP2 = &http.HTTP2Config{MaxConcurrentStreams: 2}
	s.StartTLS()
	defer s.Close()
	tr := s.Client().Transport.(*http.Transport).Clone()
	tr.Protocols = &p
	tr.HTTP2 = &http.HTTP2Config{StrictMaxConcurrentRequests: true}
	defer tr.CloseIdleConnections()
	c := &http.Client{Transport: tr, Timeout: 3 * time.Second}
	res, e := c.Get(s.URL)
	if e != nil {
		t.Fatal(e)
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, 32))
	res.Body.Close()
	if e != nil || res.ProtoMajor != 2 || res.TLS == nil || res.TLS.NegotiatedProtocol != "h2" || string(b) != "HTTP/2.0" {
		t.Fatal(res.Proto, string(b), e)
	}
}

func TestRangeCountOverride(t *testing.T) {
	t.Setenv("GODEBUG", "httpservecontentmaxranges=1")
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Range", "bytes=0-0,2-2")
	w := httptest.NewRecorder()
	http.ServeContent(w, r, "x.txt", time.Time{}, strings.NewReader("record"))
	if w.Code != 200 || w.Body.String() != "record" {
		t.Fatal(w.Code, w.Body.String())
	}
	t.Setenv("GODEBUG", "httpservecontentmaxranges=0")
	w = httptest.NewRecorder()
	http.ServeContent(w, r, "x.txt", time.Time{}, strings.NewReader("record"))
	if w.Code != 206 {
		t.Fatal(w.Code)
	}
}
