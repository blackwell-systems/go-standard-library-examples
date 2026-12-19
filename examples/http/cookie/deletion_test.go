package cookie

import (
	"net/http"
	"net/http/cookiejar"
	"testing"
)

func TestDeletionAtOtherPath(t *testing.T) {
	jar, e := cookiejar.New(&cookiejar.Options{PublicSuffixList: suffixList{}})
	if e != nil {
		t.Fatal(e)
	}
	u := fixtureURL(t, "https://api.example.test/records/create")
	jar.SetCookies(u, []*http.Cookie{{Name: "secure", Value: "fixture", Path: "/records", Secure: true}})
	jar.SetCookies(u, []*http.Cookie{{Name: "secure", Path: "/", MaxAge: -1}})
	if got := names(jar.Cookies(u)); got != "secure" {
		t.Fatal(got)
	}
	jar.SetCookies(u, []*http.Cookie{{Name: "secure", Path: "/records", MaxAge: -1}})
	if got := names(jar.Cookies(u)); got != "" {
		t.Fatal(got)
	}
}
