package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
)

var errClosed = errors.New("state owner stopped")

type operation uint8

const (
	reserve operation = iota
	release
	snapshot
	stop
)

type state struct {
	available, reserved int64
}

type reply struct {
	state
	accepted bool
}

type request struct {
	op     operation
	amount int64
	result chan reply
}

// tag::owned-transition[]
func (s *state) apply(op operation, n int64) bool {
	switch op {
	case reserve:
		if n <= 0 || n > s.available {
			return false
		}
		s.available -= n
		s.reserved += n
	case release:
		if n <= 0 || n > s.reserved {
			return false
		}
		s.reserved -= n
		s.available += n
	case snapshot, stop:
	default:
		return false
	}
	return true
}

// end::owned-transition[]

type owner struct {
	requests chan request
	done     chan struct{}
}

func newOwner(total int64, beforeReply func()) *owner {
	if total < 0 {
		panic("negative initial stock")
	}
	o := &owner{requests: make(chan request), done: make(chan struct{})}
	go o.run(state{available: total}, beforeReply)
	return o
}

// tag::owner-loop[]
func (o *owner) run(s state, beforeReply func()) {
	defer close(o.done)
	for {
		r := <-o.requests
		accepted := s.apply(r.op, r.amount)
		if beforeReply != nil {
			beforeReply()
		}
		r.result <- reply{s, accepted}
		if r.op == stop {
			return
		}
	}
}

// end::owner-loop[]

// tag::request-reply[]
func (o *owner) call(ctx context.Context, op operation,
	n int64) (reply, error) {
	if err := ctx.Err(); err != nil {
		return reply{}, err
	}
	r := request{op, n, make(chan reply, 1)}
	select {
	case <-ctx.Done():
		return reply{}, ctx.Err()
	case <-o.done:
		return reply{}, errClosed
	case o.requests <- r:
	}
	// Admission succeeded; obtain the actual transition outcome.
	return <-r.result, nil
}

// end::request-reply[]

// tag::join-owner[]
func (o *owner) shutdown() error {
	_, err := o.call(context.Background(), stop, 0)
	if err != nil && !errors.Is(err, errClosed) {
		return err
	}
	<-o.done
	return nil
}

// end::join-owner[]

func run(w io.Writer) error {
	// tag::use[]
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// The caller's context ends after the first transition
	// and before its reply.
	o := newOwner(1, cancel)

	r, err := o.call(ctx, reserve, 1)
	fmt.Fprintln(w, "first:", r.accepted, r.state, err)
	fmt.Fprintln(w, "context:", ctx.Err())

	_, err = o.call(ctx, reserve, 1)
	fmt.Fprintln(w, "second:", err)

	r, err = o.call(context.Background(), reserve, 1)
	fmt.Fprintln(w, "third:", r.accepted, r.state, err)

	fmt.Fprintln(w, "shutdown:", o.shutdown(), o.shutdown())
	_, err = o.call(context.Background(), snapshot, 0)
	fmt.Fprintln(w, "after shutdown:", err)
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
