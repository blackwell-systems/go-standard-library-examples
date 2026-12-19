package liveness

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

// tag::cancellable-resource[]
type resource struct {
	token chan struct{}
}

func newResource() *resource {
	r := &resource{token: make(chan struct{}, 1)}
	r.token <- struct{}{}
	return r
}

func (r *resource) acquire(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-r.token:
		return nil
	}
}

func (r *resource) release() { r.token <- struct{}{} }

// end::cancellable-resource[]

// tag::opposed-acquisition[]
func opposed(ctx context.Context, first, second *resource,
	held, attempting chan<- struct{}, proceed <-chan struct{},
	finished chan<- error, release <-chan struct{}) error {
	if err := first.acquire(ctx); err != nil {
		return err
	}
	defer first.release()
	held <- struct{}{}
	<-proceed
	attempting <- struct{}{}
	err := second.acquire(ctx)
	if err == nil {
		second.release()
	}
	finished <- err
	<-release
	return err
}

// end::opposed-acquisition[]

func TestCircularWaitEscapes(t *testing.T) {
	a, b := newResource(), newResource()
	ctx, cancel := context.WithCancel(context.Background())
	held, attempting := make(chan struct{}, 2), make(chan struct{}, 2)
	proceed, release := make(chan struct{}), make(chan struct{})
	results := make(chan error, 2)
	finished := make(chan error, 2)
	var wg sync.WaitGroup
	var releaseOnce, proceedOnce sync.Once
	openProceed := func() { proceedOnce.Do(func() { close(proceed) }) }
	openRelease := func() { releaseOnce.Do(func() { close(release) }) }
	defer func() { cancel(); openProceed(); openRelease(); wg.Wait() }()
	for _, pair := range [][2]*resource{{a, b}, {b, a}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- opposed(ctx, pair[0], pair[1], held,
				attempting, proceed, finished, release)
		}()
	}
	<-held
	<-held
	openProceed()
	<-attempting
	<-attempting
	if len(a.token) != 0 || len(b.token) != 0 {
		t.Fatal("both first resources must remain held")
	}
	cancel()
	// Each task keeps its first resource until the release gate.
	// Observe cancellation before either resource is made available.
	for range 2 {
		if err := <-finished; !errors.Is(err, context.Canceled) {
			t.Fatalf("acquisition = %v", err)
		}
	}
	openRelease()
	wg.Wait()
	for range 2 {
		if err := <-results; !errors.Is(err, context.Canceled) {
			t.Fatalf("joined result = %v", err)
		}
	}
	if len(a.token) != 1 || len(b.token) != 1 {
		t.Fatal("resources not restored")
	}
}

// tag::ordered-acquisition[]
func ordered(ctx context.Context, a, b *resource,
	work func()) error {
	if err := a.acquire(ctx); err != nil {
		return err
	}
	defer a.release()
	if err := b.acquire(ctx); err != nil {
		return err
	}
	defer b.release()
	work()
	return nil
}

// end::ordered-acquisition[]

func TestConsistentOrder(t *testing.T) {
	a, b := newResource(), newResource()
	var active, complete atomic.Int32
	var overlap atomic.Bool
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs <- ordered(context.Background(), a, b, func() {
				if active.Add(1) != 1 {
					overlap.Store(true)
				}
				complete.Add(1)
				active.Add(-1)
			})
		}()
	}
	close(start)
	wg.Wait()
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	if complete.Load() != 2 || overlap.Load() ||
		len(a.token) != 1 || len(b.token) != 1 {
		t.Fatal("exclusive work or resource restoration failed")
	}
}

// tag::cancellable-send[]
func send(ctx context.Context, out chan<- int, value int) error {
	select {
	case out <- value:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// end::cancellable-send[]

func TestAbandonedReceiver(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := make(chan int)
	entered := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		close(entered)
		result <- send(ctx, out, 7)
	}()
	<-entered
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("send = %v", err)
	}
}
