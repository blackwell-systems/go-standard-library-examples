package main

import (
	"bytes"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestOrder(t *testing.T) {
	var calls []string
	p, e := compile([]any{
		func(r repository) (service, error) { calls = append(calls, "service"); return newService(r) },
		func(c config) (repository, error) { calls = append(calls, "repository"); return newRepository(c) },
		func() (config, error) { calls = append(calls, "config"); return newConfig() },
	})
	if e != nil {
		t.Fatal(e)
	}
	if len(calls) != 0 {
		t.Fatal("compile invoked constructor")
	}
	values, e := p.construct()
	if e != nil {
		t.Fatal(e)
	}
	if strings.Join(calls, ",") != "config,repository,service" {
		t.Fatal(calls)
	}
	if values[reflect.TypeFor[service]()].Interface().(service).Repo.Region != "west" {
		t.Fatal(values)
	}
}
func TestInvalidGraph(t *testing.T) {
	type a struct{}
	type b struct{}
	n := 0
	fa := func(b) (a, error) { n++; return a{}, nil }
	fb := func(a) (b, error) { n++; return b{}, nil }
	for _, tc := range []struct {
		fns     []any
		message string
	}{
		{[]any{fa, fb}, "cycle"}, {[]any{fa}, "missing"},
		{[]any{newConfig, newConfig}, "duplicate"},
		{[]any{nil}, "function"},
		{[]any{func(...config) (service, error) { return service{}, nil }}, "need func"},
	} {
		if p, e := compile(tc.fns); p != nil || e == nil || !strings.Contains(e.Error(), tc.message) {
			t.Fatalf("%v %v", p, e)
		}
	}
	if n != 0 {
		t.Fatal("invalid graph invoked constructor")
	}
}
func TestExactType(t *testing.T) {
	type alternate config
	if p, e := compile([]any{func() (alternate, error) { return alternate{}, nil }, newRepository}); p != nil || e == nil || !strings.Contains(e.Error(), "missing") {
		t.Fatal(p, e)
	}
}
func TestConstructorError(t *testing.T) {
	failure := errors.New("cannot construct")
	n := 0
	p, e := compile([]any{func() (config, error) { return config{}, failure }, func(c config) (repository, error) { n++; return newRepository(c) }})
	if e != nil {
		t.Fatal(e)
	}
	if v, e := p.construct(); v != nil || !errors.Is(e, failure) || n != 0 {
		t.Fatal(v, e, n)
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
