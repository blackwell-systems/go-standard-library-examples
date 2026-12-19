package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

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

func (s *store) count() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.records) }

// authorized is an injected synthetic policy, not an authentication mechanism.
func (s *store) handler(authorized func(*http.Request) bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /records/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r) {
			http.Error(w, "denied", 403)
			return
		}
		id := r.PathValue("id")
		if id == "" || strings.Contains(id, "/") {
			http.Error(w, "id", 400)
			return
		}
		p, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64))
		if err != nil {
			var limit *http.MaxBytesError
			if errors.As(err, &limit) {
				http.Error(w, "size", 413)
			} else {
				http.Error(w, "read", 400)
			}
			return
		}
		var v Record
		if json.Unmarshal(p, &v) != nil || v.Name == "" {
			http.Error(w, "record", 400)
			return
		}
		out, code := s.commit(id, v)
		if code == http.StatusConflict {
			http.Error(w, "conflict", code)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		// A failed response write does not roll back the stored record.
		_ = json.NewEncoder(w).Encode(out)
	})
	return mux
}

var ErrResponseLimit = errors.New("response exceeds limit")
var ErrReceipt = errors.New("receipt does not match operation")

type StatusError int

func (s StatusError) Error() string { return fmt.Sprintf("HTTP status %d", s) }

// submit accepts a preconfigured, trusted local destination and operation ID.
// No retries: an error may leave the operation outcome unknown.
func submit(ctx context.Context, c *http.Client, endpoint, id string, v Record) (Receipt, error) {
	p, err := json.Marshal(v)
	if err != nil {
		return Receipt{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(p))
	if err != nil {
		return Receipt{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return Receipt{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		return Receipt{}, StatusError(resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 129))
	if err != nil {
		return Receipt{}, err
	}
	if len(b) > 128 {
		return Receipt{}, ErrResponseLimit
	}
	var result Receipt
	if err = json.Unmarshal(b, &result); err != nil {
		return Receipt{}, err
	}
	if result.ID != id || result.Name != v.Name {
		return Receipt{}, ErrReceipt
	}
	return result, nil
}
