// Package ordered transforms records concurrently and publishes the results
// in input order.
package ordered

import (
	"context"
	"errors"
	"sync"
)

var ErrPolicy = errors.New("invalid window or payload limit")

type Job struct {
	Seq   int
	Value string
}

type result struct {
	seq   int
	value string
	err   error
}

type Snapshot struct {
	Admitted, Emitted, Pending int
}

type Transform func(context.Context, Job) (string, error)

// tag::worker[]
func worker(ctx context.Context, jobs <-chan Job,
	results chan<- result, work Transform) {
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
			case results <- result{j.Seq, v, err}:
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
func (c *coordinator) dispatch(jobs chan<- Job,
	input []string, window int) (chan<- Job, Job) {
	if c.sent < len(input) && c.sent-c.emitted < window {
		return jobs, Job{c.sent, input[c.sent]}
	}
	return nil, Job{}
}

// end::admission-window[]

// tag::ordered-publication[]
func (c *coordinator) accept(r result, max int,
	publish func(string) error) error {
	if r.err != nil {
		return r.err
	}
	if len(r.value) > max {
		return ErrPolicy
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
	jobs chan<- Job, results <-chan result, window, max int,
	publish func(string) error, observe func(Snapshot)) error {
	c := coordinator{pending: make(map[int]string)}
	for c.emitted < len(input) {
		if err := ctx.Err(); err != nil {
			return err
		}
		observe(Snapshot{c.sent, c.emitted, len(c.pending)})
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
	observe(Snapshot{c.sent, c.emitted, len(c.pending)})
	return nil
}

// end::coordinate[]

// tag::input-policy[]
func checkInput(input []string, n, window, max int) error {
	if n < 1 || window < 1 || max < 0 {
		return ErrPolicy
	}
	for _, v := range input {
		if len(v) > max {
			return ErrPolicy
		}
	}
	return nil
}

// end::input-policy[]

// tag::join-workers[]
func Run(ctx context.Context, input []string,
	n, window, max int, work Transform, publish func(string) error,
	observe func(Snapshot)) error {
	if err := checkInput(input, n, window, max); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	jobs := make(chan Job)
	results := make(chan result)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() { worker(ctx, jobs, results, work) })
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
