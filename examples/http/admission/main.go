package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

type record struct {
	Name string `json:"name"`
}

var errRecord = errors.New("empty record name")

// tag::admit[]
func admit(w http.ResponseWriter, r *http.Request,
	limit int64) (record, error) {
	body := http.MaxBytesReader(w, r.Body, limit)
	p, e := io.ReadAll(body)
	if e != nil {
		return record{}, e
	}
	var v record
	if e = json.Unmarshal(p, &v); e != nil {
		return record{}, e
	}
	if v.Name == "" {
		return record{}, errRecord
	}
	return v, nil
}

// end::admit[]

func handler(w http.ResponseWriter, r *http.Request) {
	v, e := admit(w, r, 32)
	if e != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(e, &tooLarge) {
			http.Error(w, "size", 413)
			return
		}
		http.Error(w, "record", 400)
		return
	}
	w.WriteHeader(http.StatusCreated)
	fmt.Fprint(w, v.Name)
}
func main() {
	for _, p := range []string{`{"name":"oak"}`, `{"name":"oak"} {}`, `{"name":"` + strings.Repeat("x", 32) + `"}`} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/", strings.NewReader(p))
		handler(w, r)
		fmt.Printf("%d %s\n", w.Code, strings.TrimSpace(w.Body.String()))
	}
}
