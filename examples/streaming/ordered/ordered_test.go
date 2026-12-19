package ordered

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
)

var (
	errPolicy = errors.New("invalid window or payload limit")
	errSink   = errors.New("sink refused")
	errWork   = errors.New("worker failed")
)

type job struct {
	seq   int
	value string
}

type result struct {
	job
	err error
}

type snapshot struct {
	admitted, emitted, pending int
}

type transform func(context.Context, job) (string, error)

// tag::worker[]
func worker(ctx context.Context, jobs <-chan job,
	results chan<- result, work transform) {
	for {
		select {
		case <-ctx.Done():
			return
		case j, ok := <-jobs:
			if !ok {
				return
			}
			v, err := work(ctx, j)
			select {
			case results <- result{job{j.seq, v}, err}:
			case <-ctx.Done():
				return
			}
		}
	}
}

// end::worker[]

type coordinator struct {
	sent, emitted int
	pending       map[int]string
}

// tag::admission-window[]
func (c *coordinator) dispatch(jobs chan<- job,
	input []string, window int) (chan<- job, job) {
	if c.sent < len(input) && c.sent-c.emitted < window {
		return jobs, job{c.sent, input[c.sent]}
	}
	return nil, job{}
}

// end::admission-window[]

// tag::ordered-publication[]
func (c *coordinator) accept(r result, max int,
	publish func(string) error) error {
	if r.err != nil {
		return r.err
	}
	if len(r.value) > max {
		return errPolicy
	}
	c.pending[r.seq] = r.value
	for {
		v, ok := c.pending[c.emitted]
		if !ok {
			return nil
		}
		if err := publish(v); err != nil {
			return err
		}
		delete(c.pending, c.emitted)
		c.emitted++
	}
}

// end::ordered-publication[]

// tag::coordinate[]
func coordinate(ctx context.Context, input []string,
	jobs chan<- job, results <-chan result, window, max int,
	publish func(string) error, observe func(snapshot)) error {
	c := coordinator{pending: make(map[int]string)}
	for c.emitted < len(input) {
		if err := ctx.Err(); err != nil {
			return err
		}
		observe(snapshot{c.sent, c.emitted, len(c.pending)})
		send, j := c.dispatch(jobs, input, window)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case send <- j:
			c.sent++
		case r := <-results:
			if err := c.accept(r, max, publish); err != nil {
				return err
			}
		}
	}
	observe(snapshot{c.sent, c.emitted, len(c.pending)})
	return nil
}

// end::coordinate[]

// tag::input-policy[]
func checkInput(input []string, n, window, max int) error {
	if n < 1 || window < 1 || max < 0 {
		return errPolicy
	}
	for _, v := range input {
		if len(v) > max {
			return errPolicy
		}
	}
	return nil
}

// end::input-policy[]

// tag::join-workers[]
func ordered(ctx context.Context, input []string,
	n, window, max int, work transform, publish func(string) error,
	observe func(snapshot)) error {
	if err := checkInput(input, n, window, max); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	jobs := make(chan job)
	results := make(chan result)
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker(ctx, jobs, results, work)
		}()
	}
	defer func() {
		cancel()
		close(jobs)
		wg.Wait()
	}()
	return coordinate(ctx, input, jobs, results, window, max,
		publish, observe)
}

// end::join-workers[]

func TestWindow(t *testing.T) {
	first := make(chan struct{})
	var released bool
	var got []string
	var states []snapshot
	err := ordered(context.Background(), []string{"a", "b", "c", "d"},
		2, 2, 1, func(ctx context.Context, j job) (string, error) {
			if j.seq == 0 {
				select {
				case <-first:
				case <-ctx.Done():
					return "", ctx.Err()
				}
			}
			return j.value, nil
		}, func(v string) error {
			got = append(got, v)
			return nil
		}, func(s snapshot) {
			states = append(states, s)
			if s == (snapshot{2, 0, 1}) && !released {
				released = true
				close(first)
			}
		})
	if err != nil || !released || !reflect.DeepEqual(got, []string{"a", "b", "c", "d"}) {
		t.Fatalf("ordered = %v, %v; released=%v", got, err, released)
	}
	for _, s := range states {
		if s.admitted-s.emitted > 2 || s.pending > s.admitted-s.emitted {
			t.Fatalf("window exceeded: %+v", s)
		}
	}
	if states[len(states)-1] != (snapshot{4, 4, 0}) {
		t.Fatal("incomplete final state")
	}
}

func TestRefusalJoins(t *testing.T) {
	var active atomic.Int32
	var got []string
	started := make(chan struct{})
	cleaned := make(chan struct{})
	work := func(ctx context.Context, j job) (string, error) {
		active.Add(1)
		defer active.Add(-1)
		if j.seq == 1 {
			close(started)
			defer close(cleaned)
			<-ctx.Done()
			return "", ctx.Err()
		}
		select {
		case <-started:
			return j.value, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	err := ordered(context.Background(), []string{"a", "b", "c"},
		2, 2, 1, work, func(v string) error {
			got = append(got, v)
			return errSink
		}, func(snapshot) {})
	if !errors.Is(err, errSink) || active.Load() != 0 ||
		!reflect.DeepEqual(got, []string{"a"}) {
		t.Fatalf("refusal = %v, %v, active=%d", got, err, active.Load())
	}
	select {
	case <-cleaned:
	default:
		t.Fatal("worker cleanup not observed")
	}
}

func TestTerminalPolicies(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		max         int
		cancel      bool
		work        transform
		want        error
	}{
		{"oversize input", "aa", 1, false, nil, errPolicy},
		{"oversize result", "a", 1, false, func(context.Context, job) (string, error) {
			return "aa", nil
		}, errPolicy},
		{"work error", "a", 1, false, func(context.Context, job) (string, error) {
			return "", errWork
		}, errWork},
		{"pre-cancel", "a", 1, true, nil, context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.cancel {
				cancel()
			}
			var calls int
			err := ordered(ctx, []string{tc.input}, 1, 1, tc.max,
				tc.work, func(string) error { calls++; return nil }, func(snapshot) {})
			if !errors.Is(err, tc.want) || calls != 0 {
				t.Fatalf("error = %v, publication calls = %d", err, calls)
			}
		})
	}
}
