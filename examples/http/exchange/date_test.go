package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHTTPDate(t *testing.T) {
	t0 := time.Date(2026, 1, 2, 12, 0, 0, 0, time.FixedZone("WEST", -7*3600))
	wrong, e := http.ParseTime(t0.Format(http.TimeFormat))
	if e != nil || wrong.Equal(t0) || wrong.Sub(t0) != -7*time.Hour {
		t.Fatal(wrong, e)
	}
	good := t0.UTC().Format(http.TimeFormat)
	for _, s := range []string{good, t0.UTC().In(time.FixedZone("GMT", 0)).Format(time.RFC850), t0.UTC().Format(time.ANSIC)} {
		v, e := http.ParseTime(s)
		if e != nil || !v.Equal(t0) {
			t.Fatalf("%q: %v %v", s, v, e)
		}
	}
	if _, e := http.ParseTime("invalid"); e == nil {
		t.Fatal("accepted invalid")
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("If-Modified-Since", good)
	w := httptest.NewRecorder()
	http.ServeContent(w, req, "fixture.txt", t0, strings.NewReader("fixture"))
	if w.Code != http.StatusNotModified {
		t.Fatal(w.Code)
	}
	t.Logf("wrong=%s correct=%s conditional=%d", wrong.UTC().Format(http.TimeFormat), good, w.Code)
}
