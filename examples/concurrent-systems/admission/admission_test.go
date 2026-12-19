package admission

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

var (
	errFull   = errors.New("admission queue full")
	errClosed = errors.New("admission closed")
)

type task func(context.Context)

type service struct {
	mu      sync.Mutex
	closed  bool
	changed chan struct{}
	jobs    chan task
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

// tag::new-service[]
func newService(workers, capacity int) *service {
	if workers < 1 || capacity < 1 {
		panic("positive worker and queue limits required")
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &service{
		changed: make(chan struct{}),
		jobs:    make(chan task, capacity),
		ctx:     ctx, cancel: cancel,
	}
	for range workers {
		s.wg.Add(1)
		go s.worker()
	}
	return s
}

// end::new-service[]

// tag::notify-worker[]
// notifyLocked requires mu to be held.
func (s *service) notifyLocked() {
	close(s.changed)
	s.changed = make(chan struct{})
}

func (s *service) worker() {
	defer s.wg.Done()
	for run := range s.jobs {
		s.mu.Lock()
		s.notifyLocked()
		s.mu.Unlock()
		run(s.ctx)
	}
}

// end::notify-worker[]

// tag::try-admit[]
// attempt returns a notification only when the queue is full.
func (s *service) attempt(ctx context.Context, run task) (
	<-chan struct{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, errClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case s.jobs <- run:
		return nil, nil
	default:
		return s.changed, errFull
	}
}

// end::try-admit[]

// tag::admit-wait[]
func (s *service) submit(ctx context.Context, run task,
	wait bool) error {
	for {
		changed, err := s.attempt(ctx, run)
		if !wait || !errors.Is(err, errFull) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-changed:
		}
	}
}

// end::admit-wait[]

// tag::stop-admission[]
func (s *service) stopAdmission() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.jobs)
		s.notifyLocked()
	}
}

func (s *service) shutdown(cancelWork bool) {
	s.stopAdmission()
	if cancelWork {
		s.cancel()
	}
	s.wg.Wait()
	s.cancel()
}

// end::stop-admission[]

// A private observation wrapper proves the caller reached the wait path.
type observedContext struct {
	context.Context
	once    sync.Once
	waiting chan struct{}
}

func (c *observedContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.waiting) })
	return c.Context.Done()
}

func TestSaturatedAdmission(t *testing.T) {
	s := newService(1, 1)
	started, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(func() { unblock(); s.shutdown(true) })
	var completed atomic.Int32
	count := func(context.Context) { completed.Add(1) }
	if err := s.submit(context.Background(), func(context.Context) {
		close(started)
		<-release
		completed.Add(1)
	}, false); err != nil {
		t.Fatal(err)
	}
	<-started
	if err := s.submit(context.Background(), count, false); err != nil {
		t.Fatal(err)
	}
	if err := s.submit(context.Background(), count, false); err != errFull {
		t.Fatalf("full = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	observed := &observedContext{Context: ctx, waiting: make(chan struct{})}
	result := make(chan error, 1)
	go func() { result <- s.submit(observed, count, true) }()
	<-observed.waiting
	cancel()
	if err := <-result; err != context.Canceled {
		t.Fatalf("waiting cancel = %v", err)
	}
	// Another waiting caller must be woken by real capacity.
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	observed2 := &observedContext{Context: ctx2, waiting: make(chan struct{})}
	go func() { result <- s.submit(observed2, count, true) }()
	<-observed2.waiting
	unblock()
	if err := <-result; err != nil {
		t.Fatalf("admit after capacity = %v", err)
	}
	s.shutdown(false)
	if got := completed.Load(); got != 3 {
		t.Fatalf("completed = %d", got)
	}
	if err := s.submit(context.Background(), count, false); err != errClosed {
		t.Fatalf("after shutdown = %v", err)
	}
}

func TestStopWakesWaiterAndDrainJoins(t *testing.T) {
	s := newService(1, 1)
	started, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(func() { unblock(); s.shutdown(true) })
	var completed atomic.Int32
	if err := s.submit(context.Background(), func(context.Context) {
		close(started)
		<-release
		completed.Add(1)
	}, false); err != nil {
		t.Fatal(err)
	}
	<-started
	if err := s.submit(context.Background(), func(context.Context) {
		completed.Add(1)
	}, false); err != nil {
		t.Fatal(err)
	}
	ctx := &observedContext{Context: context.Background(), waiting: make(chan struct{})}
	result := make(chan error, 1)
	go func() { result <- s.submit(ctx, func(context.Context) {}, true) }()
	<-ctx.waiting
	s.stopAdmission()
	if err := <-result; err != errClosed {
		t.Fatalf("closed waiter = %v", err)
	}
	if got := completed.Load(); got != 0 {
		t.Fatalf("completion before release = %d", got)
	}
	unblock()
	s.shutdown(false)
	if got := completed.Load(); got != 2 {
		t.Fatalf("drained = %d", got)
	}
}

func TestCancelAndJoin(t *testing.T) {
	s := newService(1, 1)
	t.Cleanup(func() { s.shutdown(true) })
	started, cleaned := make(chan struct{}), make(chan struct{})
	if err := s.submit(context.Background(), func(ctx context.Context) {
		close(started)
		<-ctx.Done()
		close(cleaned)
	}, false); err != nil {
		t.Fatal(err)
	}
	<-started
	var queuedCanceled atomic.Bool
	if err := s.submit(context.Background(), func(ctx context.Context) {
		queuedCanceled.Store(ctx.Err() == context.Canceled)
	}, false); err != nil {
		t.Fatal(err)
	}
	s.shutdown(true)
	select {
	case <-cleaned:
	default:
		t.Fatal("cleanup not joined")
	}
	if !queuedCanceled.Load() {
		t.Fatal("accepted queued work did not observe canceled context")
	}
}
