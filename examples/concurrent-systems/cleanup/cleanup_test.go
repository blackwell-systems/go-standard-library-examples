package cleanup

import (
	"context"
	"errors"
	"sync"
	"testing"
)

var (
	errWork  = errors.New("task failed")
	errClose = errors.New("resource close failed")
)

type task func(context.Context) error

// tag::join-then-close[]
func execute(ctx context.Context, work []task,
	closeOwned func() error) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	if ctx.Err() != nil {
		return errors.Join(context.Cause(ctx), closeOwned())
	}
	var wg sync.WaitGroup
	for _, fn := range work {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := fn(ctx); err != nil {
				cancel(err)
			}
		}()
	}
	wg.Wait()
	return errors.Join(context.Cause(ctx), closeOwned())
}

// end::join-then-close[]

func TestFailureAndCleanup(t *testing.T) {
	entered := make(chan struct{})
	canceled := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	peerDone := make(chan struct{})
	closed := make(chan struct{})
	result := make(chan error, 1)
	done := make(chan struct{})
	defer func() { unblock(); <-done }()
	go func() {
		defer close(done)
		result <- execute(context.Background(), []task{
			func(ctx context.Context) error {
				close(entered)
				<-ctx.Done()
				close(canceled)
				<-release
				close(peerDone)
				return nil
			},
			func(context.Context) error {
				<-entered
				return errWork
			},
		}, func() error {
			select {
			case <-peerDone:
				close(closed)
				return errClose
			default:
				return errors.New("resource closed before peer completion")
			}
		})
	}()
	<-canceled
	select {
	case <-closed:
		t.Fatal("close preceded peer release")
	case <-result:
		t.Fatal("returned before peer release")
	default:
	}
	unblock()
	if err := <-result; !errors.Is(err, errWork) || !errors.Is(err, errClose) {
		t.Fatalf("joined outcome: %v", err)
	}
	select {
	case <-closed:
	default:
		t.Fatal("resource not closed")
	}
}

func TestCleanupOnly(t *testing.T) {
	err := execute(context.Background(), []task{func(context.Context) error { return nil }}, func() error { return errClose })
	if !errors.Is(err, errClose) || errors.Is(err, errWork) {
		t.Fatalf("cleanup only: %v", err)
	}
}

func TestCanceledBeforeAdmission(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errWork)
	called, closed := false, false
	err := execute(ctx, []task{func(context.Context) error { called = true; return nil }}, func() error { closed = true; return errClose })
	if called || !closed || !errors.Is(err, errWork) || !errors.Is(err, errClose) {
		t.Fatalf("called %t closed %t error %v", called, closed, err)
	}
}

func TestSuccess(t *testing.T) {
	closed := 0
	err := execute(context.Background(), nil, func() error {
		closed++
		return nil
	})
	if err != nil || closed != 1 {
		t.Fatalf("empty work: %d closes, %v", closed, err)
	}
}
