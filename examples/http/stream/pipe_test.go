package stream

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func await(t *testing.T, ch <-chan error) error {
	t.Helper()
	select {
	case err := <-ch:
		return err
	case <-time.After(3 * time.Second):
		t.Fatal("producer did not join")
		return nil
	}
}

func TestConsumerCancellationJoinsProducer(t *testing.T) {
	pr, pw := io.Pipe()
	defer pr.Close()
	defer pw.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	stop := context.AfterFunc(ctx, func() { pr.CloseWithError(ctx.Err()) })
	defer stop()
	// tag::pipe-producer[]
	go func() {
		_, err := io.WriteString(pw, "oakleaf")
		pw.CloseWithError(err)
		done <- err
	}()
	// end::pipe-producer[]
	p := make([]byte, 3)
	if _, err := io.ReadFull(pr, p); err != nil || string(p) != "oak" {
		t.Fatal(string(p), err)
	}
	cancel()
	if err := await(t, done); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestProducerFailureReachesConsumer(t *testing.T) {
	pr, pw := io.Pipe()
	defer pr.Close()
	defer pw.Close()
	failure := errors.New("synthetic record failure")
	done := make(chan error, 1)
	go func() {
		_, err := io.WriteString(pw, "oak")
		if err == nil {
			err = failure
		}
		pw.CloseWithError(err)
		done <- err
	}()
	p, err := io.ReadAll(pr)
	if !errors.Is(err, failure) || string(p) != "oak" {
		t.Fatal(string(p), err)
	}
	if err := await(t, done); !errors.Is(err, failure) {
		t.Fatal(err)
	}
}
