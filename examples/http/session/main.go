package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
)

// tag::start[]
func startSession(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "__Host-session",
		Value:    token,
		Path:     "/",
		MaxAge:   3600,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// end::start[]

// tag::token[]
func sessionToken(r *http.Request) (string, bool) {
	cookies := r.CookiesNamed("__Host-session")
	if len(cookies) != 1 {
		return "", false
	}
	return cookies[0].Value, true
}

// end::token[]

func run(w io.Writer) error {
	// tag::write[]
	rec := httptest.NewRecorder()
	startSession(rec, "k7Q")
	fmt.Fprintln(w, rec.Header().Get("Set-Cookie"))
	for _, c := range []*http.Cookie{
		{Name: "note", Value: "oak;leaf"},
		{Name: "my note", Value: "oak"},
	} {
		fmt.Fprintf(w, "%q %v\n", c.String(), c.Valid())
	}
	// end::write[]

	// tag::read[]
	for _, field := range []string{
		"__Host-session=k7Q; theme=dark",
		"__Host-session=k7Q; __Host-session=other",
		"__Host-session=k7Q; my note=oak",
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Cookie", field)
		token, ok := sessionToken(r)
		_, err := http.ParseCookie(field)
		fmt.Fprintf(w, "%q %t %d cookies, ParseCookie: %v\n",
			token, ok, len(r.Cookies()), err)
	}
	// end::read[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
