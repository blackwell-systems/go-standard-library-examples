package owner

import (
	"context"
	"errors"
	"sync"
	"testing"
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

func TestConcurrentReservations(t *testing.T) {
	o := newOwner(1, nil)
	t.Cleanup(func() { _ = o.shutdown() })
	var wg sync.WaitGroup
	responses := make(chan reply, 2)
	errs := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := o.call(context.Background(), reserve, 1)
			responses <- r
			errs <- err
		}()
	}
	wg.Wait()
	accepted := 0
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
		r := <-responses
		if r.available < 0 || r.reserved < 0 || r.available+r.reserved != 1 {
			t.Fatalf("invalid snapshot: %+v", r)
		}
		if r.accepted {
			accepted++
		}
	}
	if accepted != 1 {
		t.Fatalf("accepted = %d", accepted)
	}
	r, err := o.call(context.Background(), release, 1)
	if err != nil || !r.accepted || r.state != (state{1, 0}) {
		t.Fatalf("release = %+v, %v", r, err)
	}
}

func TestCancellationAfterAdmission(t *testing.T) {
	entered, unblock := make(chan struct{}), make(chan struct{})
	var enteredOnce, releaseOnce sync.Once
	open := func() { releaseOnce.Do(func() { close(unblock) }) }
	o := newOwner(1, func() {
		enteredOnce.Do(func() { close(entered) })
		<-unblock
	})
	t.Cleanup(func() { open(); _ = o.shutdown() })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type outcome struct {
		reply
		err error
	}
	result := make(chan outcome, 1)
	go func() {
		r, err := o.call(ctx, reserve, 1)
		result <- outcome{r, err}
	}()
	<-entered // owner applied the accepted operation before replying
	cancel()
	select {
	case <-result:
		t.Fatal("returned before reply gate")
	default:
	}
	open()
	got := <-result
	if got.err != nil || !got.accepted || got.state != (state{0, 1}) {
		t.Fatalf("admitted operation = %+v", got)
	}
}

func TestAdmissionCancellationAndShutdown(t *testing.T) {
	o := newOwner(3, nil)
	t.Cleanup(func() { _ = o.shutdown() })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := o.call(ctx, reserve, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled admission = %v", err)
	}
	r, err := o.call(context.Background(), snapshot, 0)
	if err != nil || r.state != (state{3, 0}) {
		t.Fatalf("snapshot = %+v, %v", r, err)
	}
	if err := o.shutdown(); err != nil {
		t.Fatal(err)
	}
	if _, err := o.call(context.Background(), reserve, 1); !errors.Is(err, errClosed) {
		t.Fatalf("after shutdown = %v", err)
	}
	if err := o.shutdown(); err != nil {
		t.Fatal(err)
	}
}

func TestRefusedTransition(t *testing.T) {
	o := newOwner(2, nil)
	t.Cleanup(func() { _ = o.shutdown() })
	for _, n := range []int64{-1, 0, 3} {
		r, err := o.call(context.Background(), reserve, n)
		if err != nil || r.accepted || r.state != (state{2, 0}) {
			t.Fatalf("reserve %d = %+v, %v", n, r, err)
		}
	}
}
