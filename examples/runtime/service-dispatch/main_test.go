package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestRegistration(t *testing.T) {
	var nilFn func(context.Context, quote) (price, error)
	bad := []any{nil, 1, nilFn, func(quote) (price, error) { return price{}, nil },
		func(context.Context, ...quote) (price, error) { return price{}, nil },
		func(context.Context, *quote) (price, error) { return price{}, nil },
		func(context.Context, quote) (price, bool) { return price{}, false }}
	for _, f := range bad {
		if r, err := build([]registration{{"ok", calculate}, {"bad", f}}); r != nil || err == nil {
			t.Fatalf("accepted %T", f)
		}
	}
	for _, regs := range [][]registration{{{"", calculate}}, {{"x", calculate}, {"x", greet}}} {
		if r, err := build(regs); r != nil || err == nil {
			t.Fatal("accepted registration")
		}
	}
}
func demo() (*router, error) {
	return build([]registration{{"quote", calculate}, {"greet", greet}})
}

func TestTypedDispatch(t *testing.T) {
	r, e := demo()
	if e != nil {
		t.Fatal(e)
	}
	got, e := r.call(context.Background(), "quote", []byte(`{"units":4}`))
	if e != nil || got != (price{12}) {
		t.Fatalf("%v %v", got, e)
	}
	got, e = r.call(context.Background(), "greet", []byte(`{"name":"oak"}`))
	if e != nil || got != (message{"hello oak"}) {
		t.Fatalf("%v %v", got, e)
	}
}
func TestRejectedBeforeInvocation(t *testing.T) {
	var calls atomic.Int32
	r, e := build([]registration{{"quote", func(ctx context.Context, q quote) (price, error) { calls.Add(1); return calculate(ctx, q) }}})
	if e != nil {
		t.Fatal(e)
	}
	for _, body := range []string{`null`, `[]`, ``, `{"units":"four"}`, `{"units":1,"extra":1}`, `{"units":1} {}`, `{"units":1} trailing`, strings.Repeat(" ", maxBody+1)} {
		got, e := r.call(context.Background(), "quote", []byte(body))
		if got != nil || !errors.Is(e, errBody) {
			t.Fatalf("accepted %q: %v", body, e)
		}
	}
	if got, e := r.call(context.Background(), "missing", []byte(`{}`)); got != nil || !errors.Is(e, errOperation) {
		t.Fatal(got, e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got, e := r.call(ctx, "quote", []byte(`{"units":4}`)); got != nil || !errors.Is(e, context.Canceled) {
		t.Fatal(got, e)
	}
	if calls.Load() != 0 {
		t.Fatal("invoked rejected request")
	}
}
func TestDomainAndJSONPolicy(t *testing.T) {
	r, e := demo()
	if e != nil {
		t.Fatal(e)
	}
	if got, e := r.call(context.Background(), "quote", []byte(`{"units":0}`)); got != nil || e == nil || errors.Is(e, errBody) {
		t.Fatal(got, e)
	}
	// encoding/json v1 permits duplicate keys and case-insensitive matching.
	got, e := r.call(context.Background(), "quote", []byte(`{"units":2,"UNITS":4}`))
	if e != nil || got != (price{12}) {
		t.Fatal(got, e)
	}
}
func TestContextAndConcurrency(t *testing.T) {
	type key struct{}
	r, e := build([]registration{{"check", func(ctx context.Context, q quote) (price, error) {
		if ctx.Value(key{}) != "expected" {
			return price{}, errors.New("lost context")
		}
		return calculate(ctx, q)
	}}})
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.WithValue(context.Background(), key{}, "expected")
	var wg sync.WaitGroup
	for i := 1; i <= 32; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			got, e := r.call(ctx, "check", []byte(`{"units":4}`))
			if e != nil || got != (price{12}) {
				t.Errorf("%d: %v %v", n, got, e)
			}
		}(i)
	}
	wg.Wait()
}

type typedError struct{}

func (*typedError) Error() string { return "typed nil" }
func TestTypedNilError(t *testing.T) {
	r, e := build([]registration{{"bad", func(context.Context, quote) (price, error) { var p *typedError; return price{}, p }}})
	if e != nil {
		t.Fatal(e)
	}
	got, e := r.call(context.Background(), "bad", []byte(`{}`))
	if got != nil || e == nil {
		t.Fatal(got, e)
	}
}
func TestGolden(t *testing.T) {
	var b bytes.Buffer
	if e := run(&b); e != nil {
		t.Fatal(e)
	}
	want, e := os.ReadFile("stdout.txt")
	if e != nil || !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q want %q err %v", b.Bytes(), want, e)
	}
}

var resultSink price

// Compare invocation only: no JSON parsing, lookup, or transport.
func BenchmarkInvocation(b *testing.B) {
	ctx := context.Background()
	q := quote{Units: 4}
	op, err := signature(calculate)
	if err != nil {
		b.Fatal(err)
	}
	args := []reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(q)}
	b.Run("direct", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			p, e := calculate(ctx, q)
			if e != nil {
				b.Fatal(e)
			}
			resultSink = p
		}
	})
	b.Run("reflect", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			out := op.fn.Call(args)
			if !out[1].IsNil() {
				b.Fatal(out[1])
			}
			resultSink = out[0].Interface().(price)
		}
	})
}
