// Package pool runs tasks on a fixed number of workers.
package pool

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrFull   = errors.New("queue full")
	ErrClosed = errors.New("pool closed")
)

// A Task receives the pool's context, not its caller's.
type Task func(context.Context)

type Pool struct {
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	jobs   chan Task

	mu      sync.Mutex
	closed  bool
	changed chan struct{} // closed and replaced on each change
}

// tag::new[]
func New(workers, capacity int) *Pool {
	if workers < 1 || capacity < 1 {
		panic("pool: workers and capacity must be positive")
	}
	ctx, cancel := context.WithCancel(context.Background())
	p := &Pool{
		ctx: ctx, cancel: cancel,
		jobs:    make(chan Task, capacity),
		changed: make(chan struct{}),
	}
	for range workers {
		p.wg.Go(p.work)
	}
	return p
}

func (p *Pool) work() {
	for run := range p.jobs {
		p.mu.Lock()
		p.notifyLocked() // a queue position is free
		p.mu.Unlock()
		run(p.ctx)
	}
}

// end::new[]

// tag::try-admit[]
// attempt returns a notification channel with ErrFull.
func (p *Pool) attempt(ctx context.Context, run Task) (
	<-chan struct{}, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil, ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case p.jobs <- run:
		return nil, nil
	default:
		return p.changed, ErrFull
	}
}

// TrySubmit returns ErrFull instead of waiting.
func (p *Pool) TrySubmit(run Task) error {
	_, err := p.attempt(context.Background(), run)
	return err
}

// end::try-admit[]

// tag::admit-wait[]
// Submit waits for a queue position until ctx is canceled.
func (p *Pool) Submit(ctx context.Context, run Task) error {
	for {
		changed, err := p.attempt(ctx, run)
		if err != ErrFull {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-changed:
		}
	}
}

// notifyLocked wakes every waiting caller. The caller holds mu.
func (p *Pool) notifyLocked() {
	close(p.changed)
	p.changed = make(chan struct{})
}

// end::admit-wait[]

// tag::shutdown[]
// Stop refuses new tasks; accepted tasks still run.
func (p *Pool) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.closed {
		p.closed = true
		close(p.jobs)
		p.notifyLocked()
	}
}

// Shutdown stops admission and waits for every accepted task.
// If ctx ends first, it cancels the tasks and still waits.
// It reports whether the tasks finished before ctx ended.
func (p *Pool) Shutdown(ctx context.Context) bool {
	p.Stop()
	stop := context.AfterFunc(ctx, p.cancel)
	p.wg.Wait()
	inTime := stop()
	p.cancel()
	return inTime
}

// end::shutdown[]
