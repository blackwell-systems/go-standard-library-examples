package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sync"
	"unicode/utf8"
)

// tag::types[]
type Record struct {
	Name string `json:"name"`
}

type Receipt struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type store struct {
	mu      sync.Mutex
	records map[string]Record
}

// end::types[]

func newStore() *store { return &store{records: make(map[string]Record)} }

// tag::commit-record[]
func (s *store) commit(id string, v Record) (Receipt, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if old, ok := s.records[id]; ok {
		if old != v {
			return Receipt{}, http.StatusConflict
		}
		return Receipt{id, old.Name}, http.StatusOK
	}
	s.records[id] = v
	return Receipt{id, v.Name}, http.StatusCreated
}

// end::commit-record[]

func (s *store) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.records)
}

// tag::limits[]
const (
	maxBody    = 64
	maxReceipt = 512
)

var validID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// end::limits[]

// tag::read-record[]
func readRecord(w http.ResponseWriter,
	r *http.Request) (Record, int) {
	p, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		return Record{}, http.StatusRequestEntityTooLarge
	}
	var v Record
	if err != nil || json.Unmarshal(p, &v) != nil || v.Name == "" {
		return Record{}, http.StatusBadRequest
	}
	return v, 0
}

// end::read-record[]

// tag::put-record[]
func (s *store) post(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validID.MatchString(id) {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	v, code := readRecord(w, r)
	if code != 0 {
		http.Error(w, http.StatusText(code), code)
		return
	}
	receipt, code := s.commit(id, v)
	if code == http.StatusConflict {
		http.Error(w, "id already used", code)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	// A failed write does not undo the commit.
	_ = json.NewEncoder(w).Encode(receipt)
}

// end::put-record[]

// tag::handler[]
func (s *store) handler(
	authorized func(*http.Request) bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /records/{id}", s.post)
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if !authorized(r) {
				w.Header().Set("WWW-Authenticate", "Bearer")
				http.Error(w, "unauthorized",
					http.StatusUnauthorized)
				return
			}
			mux.ServeHTTP(w, r)
		})
}

func bearer(token string) func(*http.Request) bool {
	want := []byte("Bearer " + token)
	return func(r *http.Request) bool {
		got := []byte(r.Header.Get("Authorization"))
		return subtle.ConstantTimeCompare(got, want) == 1
	}
}

// end::handler[]

var (
	ErrInput         = errors.New("invalid id or name")
	ErrResponseLimit = errors.New("response exceeds limit")
	ErrReceipt       = errors.New("receipt does not match operation")
)

type StatusError int

func (s StatusError) Error() string {
	return fmt.Sprintf("HTTP status %d", int(s))
}

type service struct {
	client *http.Client
	base   string
	token  string
}

// tag::submit[]
func (s service) submit(ctx context.Context,
	id string, v Record) (Receipt, error) {
	if !validID.MatchString(id) || !utf8.ValidString(v.Name) {
		return Receipt{}, ErrInput
	}
	p, err := json.Marshal(v)
	if err != nil {
		return Receipt{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		s.base+"/records/"+url.PathEscape(id), bytes.NewReader(p))
	if err != nil {
		return Receipt{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.token)
	resp, err := s.client.Do(req)
	if err != nil {
		return Receipt{}, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated:
		return readReceipt(resp.Body, id, v)
	default:
		return Receipt{}, StatusError(resp.StatusCode)
	}
}

// end::submit[]

// tag::read-receipt[]
func readReceipt(r io.Reader, id string, v Record) (Receipt, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxReceipt+1))
	if err != nil {
		return Receipt{}, err
	}
	if len(b) > maxReceipt {
		return Receipt{}, ErrResponseLimit
	}
	var receipt Receipt
	if err := json.Unmarshal(b, &receipt); err != nil {
		return Receipt{}, err
	}
	if receipt != (Receipt{id, v.Name}) {
		return Receipt{}, ErrReceipt
	}
	return receipt, nil
}

// end::read-receipt[]
