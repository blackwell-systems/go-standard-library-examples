package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestPropagation(t *testing.T) {
	d := time.Now().Add(time.Minute)
	ctx, cancel := context.WithDeadline(context.Background(), d)
	defer cancel()
	type key struct{}
	ctx = context.WithValue(ctx, key{}, "request-42")
	seen := make(chan *http.Request, 1)
	client := &http.Client{Transport: roundTrip(
		func(req *http.Request) (*http.Response, error) {
			seen <- req
			<-req.Context().Done()
			return nil, req.Context().Err()
		})}
	result := make(chan error, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		result <- fetch(ctx, client)
	}()
	req := <-seen
	got, ok := req.Context().Deadline()
	if !ok || !got.Equal(d) || req.Context().Value(key{}) != "request-42" {
		t.Error("request lost deadline or metadata")
	}
	if len(req.Header) != 0 {
		t.Error("metadata unexpectedly became a header")
	}
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	<-done
}

type observedBody struct {
	io.Reader
	closed bool
}

func (b *observedBody) Close() error {
	b.closed = true
	return nil
}

func TestSuccessfulCleanup(t *testing.T) {
	body := &observedBody{Reader: strings.NewReader("ready")}
	var child context.Context
	client := &http.Client{Transport: roundTrip(
		func(req *http.Request) (*http.Response, error) {
			child = req.Context()
			return &http.Response{StatusCode: 200, Body: body}, nil
		})}
	parent := context.Background()
	if err := fetch(parent, client); err != nil {
		t.Fatal(err)
	}
	if !body.closed || child == nil || child.Err() != context.Canceled || parent.Err() != nil {
		t.Fatal("missing cleanup")
	}
}
