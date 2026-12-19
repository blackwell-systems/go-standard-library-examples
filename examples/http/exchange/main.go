package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

// tag::clone[]
func inspect(r *http.Request) (string, string, bool) {
	c := r.Clone(r.Context())
	c.Header.Set("X-Record", "copy")
	return r.Header.Get("X-Record"), c.Header.Get("X-Record"),
		r.Body == c.Body
}

// end::clone[]

// tag::commit[]
func reply(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Phase", "before")
	w.Header().Set("Trailer", "X-Complete")
	w.WriteHeader(http.StatusCreated)
	w.Header().Set("X-Phase", "after")
	_, _ = io.WriteString(w, "record")
	w.Header().Set("X-Complete", "yes")
}

// end::commit[]

func main() {
	r, e := http.NewRequestWithContext(context.Background(), http.MethodPost,
		"https://fixture.test/record", strings.NewReader("oak"))
	if e != nil {
		panic(e)
	}
	defer r.Body.Close()
	r.Header.Set("X-Record", "original")
	a, b, shared := inspect(r)
	fmt.Printf("original=%s copy=%s body-shared=%t\n", a, b, shared)
	w := httptest.NewRecorder()
	reply(w, httptest.NewRequest(http.MethodGet, "/", nil))
	res := w.Result()
	defer res.Body.Close()
	p, e := io.ReadAll(res.Body)
	if e != nil {
		panic(e)
	}
	fmt.Printf("status=%d header=%s body=%s\n", res.StatusCode, res.Header.Get("X-Phase"), p)
	fmt.Printf("trailer=%s\n", res.Trailer.Get("X-Complete"))
}
