package annotations

import (
	"bytes"
	"context"
	"runtime/pprof"
	"runtime/trace"
	"testing"
)

// tag::label-scope[]
func TestLabelScope(t *testing.T) {
	parent := pprof.WithLabels(context.Background(),
		pprof.Labels("stage", "outer", "kind", "synthetic"))
	pprof.Do(parent, pprof.Labels("stage", "inner"),
		func(child context.Context) {
			v, ok := pprof.Label(child, "stage")
			if !ok || v != "inner" {
				t.Fatal("child override missing")
			}
			v, ok = pprof.Label(child, "kind")
			if !ok || v != "synthetic" {
				t.Fatal("inherited label missing")
			}
			calls := 0
			pprof.ForLabels(child, func(_, _ string) bool {
				calls++
				return false
			})
			if calls != 1 {
				t.Fatal("iteration did not stop")
			}
		})
	if v, ok := pprof.Label(parent, "stage"); !ok || v != "outer" {
		t.Fatal("parent label changed")
	}
}

// end::label-scope[]

// tag::traced-work[]
func annotated() int {
	ctx, task := trace.NewTask(context.Background(), "book-record")
	defer task.End()
	result := make(chan int, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		trace.WithRegion(ctx, "book-transform", func() {
			defer trace.StartRegion(ctx, "book-inner").End()
			trace.Log(ctx, "book-stage", "transformed")
			result <- 3
		})
	}()
	n := <-result
	<-done
	return n
}

// end::traced-work[]

func TestTraceAnnotations(t *testing.T) {
	if annotated() != 3 {
		t.Fatal("unexpected work result")
	}
}

// tag::trace-lifecycle[]
func TestTraceCapture(t *testing.T) {
	var b bytes.Buffer
	if err := trace.Start(&b); err != nil {
		t.Fatal(err)
	}
	func() {
		defer trace.Stop()
		if err := trace.Start(&bytes.Buffer{}); err == nil {
			t.Fatal("duplicate trace start succeeded")
		}
		if annotated() != 3 {
			t.Fatal("unexpected work result")
		}
	}()
	if b.Len() == 0 {
		t.Fatal("empty trace artifact")
	}
}

// end::trace-lifecycle[]

func TestTaskEndDoesNotJoin(t *testing.T) {
	_, task := trace.NewTask(context.Background(), "book-lifetime")
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		close(started)
		<-release
	}()
	defer func() { close(release); <-done }()
	<-started
	task.End()
	select {
	case <-done:
		t.Fatal("unexpected completion before release")
	default:
	}
}
