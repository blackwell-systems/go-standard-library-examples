package stream

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFullDuplexExchange(t *testing.T) {
	handlerDone := make(chan error, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The controlled HTTP/1 peer permits reads after a response flush.
		ctrl := http.NewResponseController(w)
		err := ctrl.EnableFullDuplex()
		if err != nil {
			handlerDone <- err
			return
		}
		p := make([]byte, 3)
		if _, err = io.ReadFull(r.Body, p); err != nil || string(p) != "oak" {
			handlerDone <- fmt.Errorf("first record: %q: %v", p, err)
			return
		}
		if _, err = io.WriteString(w, "ack"); err != nil {
			handlerDone <- err
			return
		}
		if err = ctrl.Flush(); err != nil {
			handlerDone <- err
			return
		}
		if _, err = io.ReadFull(r.Body, p); err != nil || string(p) != "end" {
			handlerDone <- fmt.Errorf("second record: %q: %v", p, err)
			return
		}
		if _, err = io.WriteString(w, "done"); err != nil {
			handlerDone <- err
			return
		}
		handlerDone <- nil
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	pr, pw := io.Pipe()
	defer pr.Close()
	defer pw.Close()
	stop := context.AfterFunc(ctx, func() { pr.CloseWithError(ctx.Err()) })
	defer stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL, pr)
	if err != nil {
		t.Fatal(err)
	}
	firstWritten := make(chan error, 1)
	sendSecond := make(chan struct{})
	producerDone := make(chan error, 1)
	go func() {
		_, err := io.WriteString(pw, "oak")
		firstWritten <- err
		if err == nil {
			select {
			case <-sendSecond:
				_, err = io.WriteString(pw, "end")
			case <-ctx.Done():
				err = ctx.Err()
			}
		}
		pw.CloseWithError(err)
		producerDone <- err
	}()
	joined := false
	defer func() {
		cancel()
		pr.Close()
		if !joined {
			_ = await(t, producerDone)
		}
	}()
	c := srv.Client()
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.ProtoMajor != 1 {
		t.Fatal(res.Proto)
	}
	if err = await(t, firstWritten); err != nil {
		t.Fatal(err)
	}
	prefix := make([]byte, 3)
	if _, err = io.ReadFull(res.Body, prefix); err != nil || string(prefix) != "ack" {
		t.Fatal(string(prefix), err)
	}
	close(sendSecond)
	suffix, err := io.ReadAll(io.LimitReader(res.Body, 16))
	if err != nil || string(suffix) != "done" {
		t.Fatal(string(suffix), err)
	}
	if err = await(t, handlerDone); err != nil {
		t.Fatal(err)
	}
	err = await(t, producerDone)
	joined = true
	if err != nil {
		t.Fatal(err)
	}
}
