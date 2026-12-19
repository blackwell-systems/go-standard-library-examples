package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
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
	p, err := io.ReadAll(body)
	if err != nil {
		return record{}, err
	}
	var v record
	if err := json.Unmarshal(p, &v); err != nil {
		return record{}, err
	}
	if v.Name == "" {
		return record{}, errRecord
	}
	return v, nil
}

// end::admit[]

// tag::create[]
func create(w http.ResponseWriter, r *http.Request) {
	v, err := admit(w, r, 32)
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		http.Error(w, "record too large",
			http.StatusRequestEntityTooLarge)
		return
	case err != nil:
		http.Error(w, "invalid record", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(v)
}

// end::create[]

func run(w io.Writer) error {
	// tag::submit[]
	for _, body := range []string{
		`{"name":"oak"}`,
		`{"name":"oak"} {}`,
		`{"name":"oak"}` + strings.Repeat(" ", 32),
		`{"name":""}`,
	} {
		rec := httptest.NewRecorder()
		create(rec, httptest.NewRequest("POST", "/records",
			strings.NewReader(body)))
		fmt.Fprintf(w, "%d %s", rec.Code, rec.Body)
	}
	// end::submit[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
