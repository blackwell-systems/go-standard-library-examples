package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestConcurrentPublication(t *testing.T) {
	var s settings
	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := s.get(); got != "ready" {
				t.Errorf("settings: %q", got)
			}
		}()
	}
	wg.Wait()
}

func TestConcurrentAdapters(t *testing.T) {
	var actions, values, pairs atomic.Int32
	failure := errors.New("configuration unavailable")
	action := sync.OnceFunc(func() { actions.Add(1) })
	value := sync.OnceValue(func() string {
		values.Add(1)
		return "worker"
	})
	pair := sync.OnceValues(func() (int, error) {
		pairs.Add(1)
		return 0, failure
	})
	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			action()
			if got := value(); got != "worker" {
				t.Errorf("value: %q", got)
			}
			if n, err := pair(); n != 0 || err != failure {
				t.Errorf("pair: %d %v", n, err)
			}
		}()
	}
	wg.Wait()
	if actions.Load() != 1 || values.Load() != 1 || pairs.Load() != 1 {
		t.Fatal("initializer executed more than once")
	}
}

func recovered(f func()) (p any) {
	defer func() { p = recover() }()
	f()
	return nil
}

func TestPanicPolicy(t *testing.T) {
	failure := errors.New("initializer panic")
	var once sync.Once
	calls := 0
	init := func() { calls++; panic(failure) }
	if got := recovered(func() { once.Do(init) }); got != failure {
		t.Fatalf("first Do panic: %v", got)
	}
	if got := recovered(func() { once.Do(init) }); got != nil || calls != 1 {
		t.Fatalf("second Do: panic=%v calls=%d", got, calls)
	}
	for _, name := range []string{"OnceFunc", "OnceValue", "OnceValues"} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			fail := func() { calls++; panic(failure) }
			var f func()
			switch name {
			case "OnceFunc":
				f = sync.OnceFunc(fail)
			case "OnceValue":
				value := sync.OnceValue(func() int { fail(); return 0 })
				f = func() { _ = value() }
			case "OnceValues":
				pair := sync.OnceValues(func() (int, error) { fail(); return 0, nil })
				f = func() { _, _ = pair() }
			}
			for range 2 {
				if got := recovered(f); got != failure {
					t.Fatalf("panic: %v", got)
				}
			}
			if calls != 1 {
				t.Fatalf("calls: %d", calls)
			}
		})
	}
}

// A once-only start is not a completion barrier. All shared observations
// use channels or atomics, so this is a logical defect, not a data race.
func TestStartOnlyCounterexample(t *testing.T) {
	var started atomic.Bool
	startOnly := func(f func()) {
		if started.CompareAndSwap(false, true) {
			f()
		}
	}
	entered := make(chan struct{})
	release := make(chan struct{})
	completed := make(chan struct{})
	go func() {
		startOnly(func() {
			close(entered)
			<-release
		})
		close(completed)
	}()
	<-entered
	startOnly(func() { t.Error("second initializer executed") })
	// The second call returned even though the first initializer cannot
	// finish until release is closed below.
	select {
	case <-completed:
		t.Error("initializer completed before release")
	default:
	}
	close(release)
	<-completed
}
