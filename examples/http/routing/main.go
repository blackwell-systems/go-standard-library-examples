package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

// tag::routes[]
func routes() *http.ServeMux {
	m := http.NewServeMux()
	m.HandleFunc("GET /records/{id}", recordID)
	m.HandleFunc("GET /records/latest", latest)
	return m
}
func recordID(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, r.PathValue("id"))
}
func latest(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "latest record")
}

// end::routes[]

func main() {
	m := routes()
	for _, p := range []string{"/records/oak%2Fleaf", "/records/latest"} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, p, nil)
		m.ServeHTTP(w, r)
		fmt.Printf("%d %s\n", w.Code, w.Body.String())
	}
	w := httptest.NewRecorder()
	m.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/records/oak", nil))
	fmt.Printf("%d allow=%s\n", w.Code, w.Header().Get("Allow"))
}
