package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// tag::transport[]
type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

// end::transport[]

// tag::request[]
func fetch(ctx context.Context, client *http.Client) error {
	ctx, cancel := context.WithTimeout(ctx, time.Hour)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://example.invalid/status", nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}

// end::request[]

// tag::adapter[]
func waitingClient(entered chan<- struct{}) *http.Client {
	return &http.Client{Transport: roundTrip(
		func(req *http.Request) (*http.Response, error) {
			close(entered)
			<-req.Context().Done()
			return nil, req.Context().Err()
		})}
}

// end::adapter[]

// tag::caller[]
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered := make(chan struct{})
	result := make(chan error, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		result <- fetch(ctx, waitingClient(entered))
	}()
	<-entered
	cancel()
	err := <-result
	<-done
	fmt.Println("canceled:", errors.Is(err, context.Canceled))
	fmt.Println("completed")
}

// end::caller[]
