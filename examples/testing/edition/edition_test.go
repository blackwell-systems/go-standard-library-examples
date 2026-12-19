package edition

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// tag::loop-operations[]
func TestLoopOperations(t *testing.T) {
	var last int
	result := testing.Benchmark(func(b *testing.B) {
		count := 0
		for b.Loop() {
			count++
		}
		last = count
	})
	if result.N <= 0 || last != result.N {
		t.Fatalf("operations %d, result N %d", last, result.N)
	}
}

// end::loop-operations[]

// tag::parallel-operations[]
func TestParallelOperations(t *testing.T) {
	var last int64
	result := testing.Benchmark(func(b *testing.B) {
		var count atomic.Int64
		b.SetParallelism(2)
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				count.Add(1)
			}
		})
		last = count.Load()
	})
	if result.N <= 0 || last != int64(result.N) {
		t.Fatalf("operations %d, result N %d", last, result.N)
	}
}

// end::parallel-operations[]

// tag::settled-deadline[]
func TestSettledDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		var done atomic.Bool
		go func() {
			<-ctx.Done()
			done.Store(true)
		}()
		synctest.Wait()
		if done.Load() || ctx.Err() != nil {
			t.Fatal("finished before the deadline")
		}
		synctest.Sleep(time.Second)
		if !done.Load() || ctx.Err() != context.DeadlineExceeded {
			t.Fatal("not finished at the deadline")
		}
	})
}

// end::settled-deadline[]

func TestEqualDeadlineSleepers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		a, b := make(chan struct{}), make(chan struct{})
		go func() { time.Sleep(time.Second); close(a) }()
		go func() { time.Sleep(time.Second); close(b) }()
		synctest.Wait()
		select {
		case <-a:
			t.Fatal("early completion")
		default:
		}
		synctest.Sleep(time.Second)
		for _, ch := range []chan struct{}{a, b} {
			select {
			case <-ch:
			default:
				t.Fatal("sleeper not settled")
			}
		}
		if time.Since(start) != time.Second {
			t.Fatal("unexpected synthetic elapsed time")
		}
	})
}
