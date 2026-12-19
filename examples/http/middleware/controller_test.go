package middleware

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type opaque struct{ http.ResponseWriter }
type transparent struct{ http.ResponseWriter }

// tag::unwrap[]
func (w transparent) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// end::unwrap[]

func TestControllerCapabilityDelegation(t *testing.T) {
	recorder := httptest.NewRecorder()
	if err := http.NewResponseController(opaque{recorder}).Flush(); !errors.Is(err, http.ErrNotSupported) {
		t.Fatalf("opaque flush: %v", err)
	}
	if recorder.Flushed {
		t.Fatal("opaque wrapper unexpectedly flushed")
	}
	wrapped := transparent{recorder}
	if _, ok := any(wrapped).(http.Flusher); ok {
		t.Fatal("wrapper unexpectedly implements Flusher")
	}
	if err := http.NewResponseController(wrapped).Flush(); err != nil || !recorder.Flushed {
		t.Fatalf("transparent flush: %v", err)
	}
	if _, _, err := http.NewResponseController(wrapped).Hijack(); !errors.Is(err, http.ErrNotSupported) {
		t.Fatalf("recorder hijack: %v", err)
	}
}

func TestFlushBeforeHandlerReturn(t *testing.T) {
	release := make(chan struct{})
	done := make(chan struct{})
	flushResult := make(chan error, 1)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(done)
		wrapped := transparent{w}
		fmt.Fprint(wrapped, "prefix")
		flushResult <- http.NewResponseController(wrapped).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		fmt.Fprint(wrapped, "suffix")
	}))
	defer s.Close()
	defer close(release)
	c := s.Client()
	c.Timeout = 5 * time.Second
	resp, err := c.Get(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b := make([]byte, len("prefix"))
	if _, err := io.ReadFull(resp.Body, b); err != nil || string(b) != "prefix" {
		t.Fatalf("prefix: %q %v", b, err)
	}
	if err := <-flushResult; err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
		t.Fatal("handler returned before release")
	default:
	}
	// The suffix is deliberately not consumed: closing the body releases
	// the client resource, and cleanup releases and joins the local handler.
}
