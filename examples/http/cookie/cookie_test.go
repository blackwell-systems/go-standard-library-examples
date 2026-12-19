package cookie

import (
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"time"
)

type suffixList struct{}

func (suffixList) PublicSuffix(string) string { return "test" }
func (suffixList) String() string             { return "synthetic test suffix" }

func fixtureURL(t *testing.T, s string) *url.URL {
	t.Helper()
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func names(cookies []*http.Cookie) string {
	var names []string
	for _, c := range cookies {
		names = append(names, c.Name)
	}
	return strings.Join(names, ",")
}

func TestJarScopeAndDeletion(t *testing.T) {
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: suffixList{}})
	if err != nil {
		t.Fatal(err)
	}
	origin := fixtureURL(t, "https://api.example.test/records/create")
	// tag::jar-scope[]
	jar.SetCookies(origin, []*http.Cookie{
		{Name: "host", Value: "fixture", Path: "/"},
		{Name: "domain", Value: "fixture",
			Domain: "example.test", Path: "/"},
		{Name: "secure", Value: "fixture",
			Secure: true, Path: "/records"},
		{Name: "expired", Value: "fixture",
			Expires: time.Unix(1, 0)},
		{Name: "public", Value: "fixture",
			Domain: "test", Path: "/"},
	})
	// end::jar-scope[]
	for _, tc := range []struct{ raw, want string }{
		{"https://api.example.test/records/a", "secure,host,domain"},
		{"http://api.example.test/records/a", "host,domain"},
		{"https://api.example.test/recordset", "host,domain"},
		{"https://other.example.test/records/a", "domain"},
		{"https://outside.test/records/a", ""},
	} {
		if got := names(jar.Cookies(fixtureURL(t, tc.raw))); got != tc.want {
			t.Fatalf("%s: %q, want %q", tc.raw, got, tc.want)
		}
	}
	jar.SetCookies(origin, []*http.Cookie{{Name: "host", Path: "/", MaxAge: -1}})
	if got := names(jar.Cookies(origin)); got != "secure,domain" {
		t.Fatal(got)
	}
}

func TestSetCookieFieldsAndParse(t *testing.T) {
	h := make(http.Header)
	h.Add("Set-Cookie", "a=fixture; Path=/; Secure; HttpOnly")
	h.Add("Set-Cookie", "b=fixture; Expires=Fri, 02 Jan 2037 12:00:00 GMT; SameSite=Lax")
	res := &http.Response{Header: h}
	c := res.Cookies()
	if len(c) != 2 || c[0].Name != "a" || !c[0].Secure || !c[0].HttpOnly || c[1].Name != "b" || c[1].SameSite != http.SameSiteLaxMode || c[1].Expires.IsZero() {
		t.Fatal("cookie representation")
	}
	if _, err := http.ParseSetCookie("bad name=value"); err == nil {
		t.Fatal("invalid name accepted")
	}
}
