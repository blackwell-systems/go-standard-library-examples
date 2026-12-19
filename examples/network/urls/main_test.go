package main

import (
	"net/url"
	"strings"
	"testing"
)

func TestComponents(t *testing.T) {
	u, e := url.Parse("https://[2001:db8::1]:8443/a%2Fb?q=a+b#x%2Fy")
	if e != nil || u.Hostname() != "2001:db8::1" || u.Port() != "8443" || u.Path != "/a/b" || u.EscapedPath() != "/a%2Fb" || u.Fragment != "x/y" || u.EscapedFragment() != "x%2Fy" || u.RequestURI() != "/a%2Fb?q=a+b" {
		t.Fatal(e)
	}
	u.RawPath = "/different"
	u.RawFragment = "different"
	if u.EscapedPath() != "/a/b" || u.EscapedFragment() != "x/y" {
		t.Fatal("invalid raw hint used")
	}
	if url.QueryEscape("a b+c") != "a+b%2Bc" || url.PathEscape("a b+c") != "a%20b+c" {
		t.Fatal("escape rules")
	}
	p, e := url.PathUnescape("a+b")
	if e != nil || p != "a+b" {
		t.Fatal(e)
	}
	q, e := url.QueryUnescape("a+b")
	if e != nil || q != "a b" {
		t.Fatal(e)
	}
	if _, e = url.ParseRequestURI("relative/path"); e == nil {
		t.Fatal("relative URI accepted")
	}
	r, e := url.Parse("relative/path")
	if e != nil || r.IsAbs() {
		t.Fatal(e)
	}
}
func TestReferencePolicy(t *testing.T) {
	base, _ := url.Parse("https://api.example.test/v1/")
	u, e := resolve(base, url.PathEscape("a/b"))
	if e != nil || u.EscapedPath() != "/v1/a%2Fb" {
		t.Fatal(e)
	}
	for _, ref := range []string{"//other.example.test/x", "http://api.example.test/x", "https://api.example.test:443/x", "https://name@api.example.test/x", "https:opaque", "#part"} {
		if _, e = resolve(base, ref); e == nil {
			t.Fatalf("admitted %q", ref)
		}
	}
	u, e = resolve(base, "../other")
	if e != nil || u.Path != "/other" {
		t.Fatal("authority policy is not path containment", e)
	}
	joined := base.JoinPath("..", "other")
	if joined.Path != "/other" {
		t.Fatal("join not containment")
	}
}
func TestQueryErrorsAndMultiplicity(t *testing.T) {
	raw := "k=first&k=second&empty&bad=%zz&semi=a;b&ok=a%3Bb"
	q, e := url.ParseQuery(raw)
	if e == nil || q.Get("k") != "first" || len(q["k"]) != 2 || !q.Has("empty") || q.Get("empty") != "" || q.Has("absent") || q.Get("absent") != "" || q.Get("ok") != "a;b" || q.Has("bad") || q.Has("semi") {
		t.Fatal("partial result", e)
	}
	u := url.URL{RawQuery: raw}
	if u.Query().Get("ok") != "a;b" {
		t.Fatal("Query discards parse error")
	}
	q.Set("k", "replacement")
	q.Add("k", "again")
	if q.Encode() != "empty=&k=replacement&k=again&ok=a%3Bb" {
		t.Fatal(q.Encode())
	}
}
func TestRedactionBoundary(t *testing.T) {
	u, e := url.Parse("https://example-user:fixture-password@api.example.test/a?token=fixture-query")
	if e != nil {
		t.Fatal(e)
	}
	s := u.Redacted()
	if strings.Contains(s, "fixture-password") || !strings.Contains(s, "example-user") || !strings.Contains(s, "fixture-query") {
		t.Fatal("Redacted masks password only")
	}
}
