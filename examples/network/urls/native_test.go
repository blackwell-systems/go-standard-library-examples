//go:build go1.27

package main

import (
	"context"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestCloneIsolation(t *testing.T) {
	var nilURL *url.URL
	if nilURL.Clone() != nil {
		t.Fatal("nil URL")
	}
	var nilValues url.Values
	if nilValues.Clone() != nil {
		t.Fatal("nil Values")
	}
	u, _ := url.Parse("https://synthetic@api.example.test/a%2Fb?q=1")
	c := u.Clone()
	if c == u || c.User == u.User || c.String() != u.String() {
		t.Fatal("clone identity")
	}
	c.Path = "/other"
	c.User = url.User("another")
	if u.Path != "/a/b" || u.User.Username() != "synthetic" {
		t.Fatal("URL alias")
	}
	v := url.Values{"k": {"one", "two"}, "nil": nil}
	w := v.Clone()
	w["k"][0] = "changed"
	w.Set("other", "yes")
	if v["k"][0] != "one" || v.Has("other") || w["nil"] != nil {
		t.Fatal("Values alias")
	}
}
func TestPinnedURLPolicies(t *testing.T) {
	// Parent runs isolated subprocesses; no production or shared test overrides.
	mode := os.Getenv("BOOK_NET_POLICY_CHILD")
	if mode == "" {
		for _, tc := range []struct{ mode, debug string }{{"default", ""}, {"custom", "urlmaxqueryparams=5"}, {"zero", "urlmaxqueryparams=0"}} {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPinnedURLPolicies$")
			for _, e := range os.Environ() {
				if !strings.HasPrefix(e, "GODEBUG=") && !strings.HasPrefix(e, "BOOK_NET_POLICY_CHILD=") {
					cmd.Env = append(cmd.Env, e)
				}
			}
			cmd.Env = append(cmd.Env, "BOOK_NET_POLICY_CHILD="+tc.mode, "GODEBUG="+tc.debug)
			b, e := cmd.CombinedOutput()
			cancel()
			if e != nil {
				t.Fatalf("%s: %v %s", tc.mode, e, b)
			}
		}
		return
	}
	check := func(n int, ok bool) {
		t.Helper()
		q, e := url.ParseQuery(strings.Repeat("x=1&", n-1) + "x=1")
		if ok {
			if e != nil || len(q["x"]) != n {
				t.Fatal("accepted bound", n, e)
			}
		} else if e == nil || len(q) != 0 {
			t.Fatal("rejected bound", n, e)
		}
	}
	switch mode {
	case "default":
		check(10000, true)
		check(10001, false)
	case "custom":
		check(4, true)
		check(5, false)
	case "zero":
		check(10001, true)
	default:
		t.Fatal("unknown child mode")
	}
	if _, e := url.Parse("http://host:1,other:2/x"); e == nil {
		t.Fatal("strict HTTP colon policy")
	}
	if _, e := url.Parse("postgres://host:1,other:2/x"); e != nil {
		t.Fatal("non-HTTP parse policy", e)
	}
}
